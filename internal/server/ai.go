package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/ai"
	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

func (s *Server) aiRoutes() {
	s.handle("GET /api/v1/ai", signedIn, s.aiConfig)
	s.handle("PUT /api/v1/ai", ownerOnly.demoDenied().humansOnly(), s.setAIConfig)
	s.handle("DELETE /api/v1/ai", ownerOnly.demoDenied().humansOnly(), s.deleteAIConfig)
	s.handle("POST /api/v1/ai/test", ownerOnly.demoDenied().humansOnly(), s.testAI)
	s.handle("POST /api/v1/ask", signedIn, s.ask)
	s.handle("POST /api/v1/items/{id}/summary", signedIn, s.summary)
	s.handle("POST /api/v1/rules/draft", signedIn, s.draftRule)
}

const aiSetting = "ai"

var (
	errNoAI      = &failure{http.StatusConflict, "no_ai", "No AI is set up on this server. The owner sets it up in Settings."}
	errAIConfig  = &failure{http.StatusBadRequest, "ai_config", "Choose a provider and a model; every provider but Ollama needs a key."}
	errAI        = &failure{http.StatusBadGateway, "ai_failed", "The AI did not answer. Try again, or check the provider in Settings."}
	errDeclined  = &failure{http.StatusUnprocessableEntity, "ai_declined", "The AI declined to answer this."}
	errAILimit   = &failure{http.StatusTooManyRequests, "ai_limit", "That is a lot of questions in a minute. Wait a moment."}
	errNoMatter  = &failure{http.StatusUnprocessableEntity, "nothing_found", "Nothing you follow speaks of that. Try other words."}
	errNoRule    = &failure{http.StatusUnprocessableEntity, "no_rule", "That does not read as a rule. Try “mark read what mentions …”."}
	errQuestion  = &failure{http.StatusBadRequest, "question", "Write a question of up to 500 characters."}
	languageName = map[string]string{"it": "Italian", "en": "English"}
)

// loadAI reads the owner's configuration; ok is false when there is none.
func (s *Server) loadAI(ctx context.Context) (c ai.Config, ok bool, err error) {
	if s.Demo {
		// The demo's AI is pretend: it answers from the articles, reaches no one and costs nothing.
		return ai.Config{Provider: ai.Demo, Model: ai.Demo, Tag: true}, true, nil
	}
	raw, err := s.Store.Setting(ctx, aiSetting)
	if errors.Is(err, store.ErrNotFound) {
		return c, false, nil
	}
	if err != nil {
		return c, false, err
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		return c, false, err
	}
	return c, c.Check() == nil, nil
}

// model is the configured model, counting one use by v against the limit.
func (s *Server) model(ctx context.Context, v *visitor) (ai.Model, ai.Config, error) {
	c, ok, err := s.loadAI(ctx)
	if err != nil {
		return nil, c, err
	}
	if !ok {
		return nil, c, errNoAI
	}
	if !s.aiLimit.allow(v.user.ID, s.Now()) {
		return nil, c, errAILimit
	}
	m, err := ai.New(c, s.ModelHTTP)
	return m, c, err
}

func (s *Server) complete(ctx context.Context, m ai.Model, p ai.Prompt) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	out, err := m.Complete(ctx, p)
	switch {
	case errors.Is(err, ai.ErrDeclined):
		return "", errDeclined
	case err != nil:
		s.Log.Warn("ai", "err", err)
		return "", errAI
	case out == "":
		return "", errAI
	}
	return out, nil
}

type aiView struct {
	Provider string `json:"provider"`
	BaseURL  string `json:"baseUrl"`
	Model    string `json:"model"`
	HasKey   bool   `json:"hasKey"`
	Ready    bool   `json:"ready"`
	Tag      bool   `json:"tag"`
	// Embed names what makes the vectors of articles: the model, or "words" when the server makes them itself.
	Embed       string `json:"embed"`
	EmbedURL    string `json:"embedUrl,omitempty"`
	HasEmbedKey bool   `json:"hasEmbedKey,omitempty"`
}

func (s *Server) aiConfig(w http.ResponseWriter, r *http.Request, v *visitor) error {
	c, ok, err := s.loadAI(r.Context())
	if err != nil {
		return err
	}
	view := aiView{Provider: c.Provider, Model: c.Model, Ready: ok, Tag: ok && c.Tag, Embed: embedName(c, ok)}
	if v.user.Owner() {
		view.BaseURL, view.HasKey, view.EmbedURL, view.HasEmbedKey = c.BaseURL, c.Key != "", c.EmbedURL, c.EmbedKey != ""
	}
	s.answer(w, http.StatusOK, view)
	return nil
}

func (s *Server) setAIConfig(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in ai.Config
	if err := read(r, &in); err != nil {
		return err
	}
	old, _, err := s.loadAI(r.Context())
	if err != nil {
		return err
	}
	// An empty key keeps the one saved, so that changing the model does not ask for the key again.
	if strings.TrimSpace(in.Key) == "" && in.Provider == old.Provider {
		in.Key = old.Key
	}
	if strings.TrimSpace(in.EmbedKey) == "" && strings.TrimSpace(in.EmbedURL) == old.EmbedURL {
		in.EmbedKey = old.EmbedKey
	}
	if err := in.Check(); err != nil {
		return errAIConfig
	}
	raw, err := json.Marshal(in)
	if err != nil {
		return err
	}
	if err := s.Store.SetSetting(r.Context(), aiSetting, raw); err != nil {
		return err
	}
	s.answer(w, http.StatusOK, aiView{Provider: in.Provider, BaseURL: in.BaseURL, Model: in.Model, HasKey: in.Key != "", Ready: true, Tag: in.Tag,
		Embed: embedName(in, true), EmbedURL: in.EmbedURL, HasEmbedKey: in.EmbedKey != ""})
	s.wakeTagger()
	s.wakeVectors()
	return nil
}

// embedName is the embedding model of c, or "words" when the server makes vectors itself.
func embedName(c ai.Config, ok bool) string {
	if !ok || c.EmbedModel == "" {
		return "words"
	}
	return c.EmbedModel
}

func (s *Server) deleteAIConfig(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.Store.DeleteSetting(r.Context(), aiSetting); err != nil {
		return err
	}
	s.wakeVectors()
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) testAI(w http.ResponseWriter, r *http.Request, v *visitor) error {
	m, c, err := s.model(r.Context(), v)
	if err != nil {
		return err
	}
	out, err := s.complete(r.Context(), m, ai.Prompt{System: "You check that a connection works.", Ask: "Answer with the word OK.", Quick: true, Task: ai.TaskTest})
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]string{"answer": content.Shorten(out, 200), "model": c.Model})
	return nil
}

func lang(raw string) string {
	if _, ok := languageName[raw]; ok {
		return raw
	}
	return "en"
}

type source struct {
	N      int    `json:"n"`
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Source string `json:"source"`
	URL    string `json:"url"`
}

var citation = regexp.MustCompile(`\[(\d{1,2})\]`)

func (s *Server) ask(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Question string `json:"question"`
		Lang     string `json:"lang"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	in.Question = strings.TrimSpace(in.Question)
	if in.Question == "" || len([]rune(in.Question)) > 500 {
		return errQuestion
	}
	m, _, err := s.model(r.Context(), v)
	if err != nil {
		return err
	}
	found, err := s.material(r.Context(), v.user.ID, in.Question, 12)
	if err != nil {
		return err
	}
	if len(found) == 0 {
		return errNoMatter
	}
	var data strings.Builder
	sources := make([]source, len(found))
	for i, it := range found {
		sources[i] = source{N: i + 1, ID: it.ID, Title: it.Title, Source: it.SourceName, URL: it.URL}
		text := content.Text(it.Content, 3000)
		if text == "" {
			text = it.Summary
		}
		fmt.Fprintf(&data, "<article n=\"%d\" source=\"%s\" date=\"%s\">\n<title>%s</title>\n%s\n</article>\n", i+1,
			html.EscapeString(it.SourceName), it.Published.UTC().Format("2006-01-02"), html.EscapeString(it.Title), html.EscapeString(text))
	}
	answer, err := s.complete(r.Context(), m, ai.Prompt{
		System: "You answer questions about the articles a person follows in their feed reader, using only the " +
			"articles given. Cite every claim with the number of its article in square brackets, such as [2]. If the " +
			"articles do not answer the question, say so in one sentence. Be brief: a few short paragraphs at most, " +
			"plain text without headings. Answer in " + languageName[lang(in.Lang)] + ".",
		Data: data.String(),
		Ask:  "Question: " + in.Question,
		Task: ai.TaskAsk,
	})
	if err != nil {
		return err
	}
	// Only the articles the answer cites are listed, in the order they were numbered.
	cited := map[int]bool{}
	for _, m := range citation.FindAllStringSubmatch(answer, -1) {
		n, _ := strconv.Atoi(m[1])
		cited[n] = true
	}
	var used []source
	for _, src := range sources {
		if cited[src.N] {
			used = append(used, src)
		}
	}
	if used == nil {
		used = []source{}
	}
	s.answer(w, http.StatusOK, map[string]any{"answer": answer, "sources": used})
	return nil
}

func (s *Server) summary(w http.ResponseWriter, r *http.Request, v *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	var in struct {
		Lang string `json:"lang"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	l := lang(in.Lang)
	it, err := s.Store.Item(r.Context(), v.user.ID, id)
	if errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	if text, err := s.Store.Summary(r.Context(), id, l); err == nil {
		s.answer(w, http.StatusOK, map[string]string{"summary": text})
		return nil
	} else if !errors.Is(err, store.ErrNotFound) {
		return err
	}
	m, c, err := s.model(r.Context(), v)
	if err != nil {
		return err
	}
	text := content.Text(it.Content, 20000)
	if text == "" {
		text = it.Summary
	}
	out, err := s.complete(r.Context(), m, ai.Prompt{
		System: "You summarise one article for a busy reader: three to five short bullet points with what is new, " +
			"what is claimed and by whom, and numbers that matter. Plain text, each point on its own line starting " +
			"with “• ”. No introduction. Write in " + languageName[l] + ".",
		Data:  "<article>\n<title>" + html.EscapeString(it.Title) + "</title>\n" + html.EscapeString(text) + "\n</article>",
		Ask:   "Summarise the article.",
		Quick: true,
		Task:  ai.TaskSummary,
	})
	if err != nil {
		return err
	}
	if err := s.Store.SetSummary(r.Context(), id, l, out, c.Model, s.Now()); err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]string{"summary": out})
	return nil
}

func (s *Server) draftRule(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Text string `json:"text"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	in.Text = strings.TrimSpace(in.Text)
	if in.Text == "" || len([]rune(in.Text)) > 500 {
		return errQuestion
	}
	subs, err := s.Store.Subscriptions(r.Context(), v.user.ID)
	if err != nil {
		return err
	}
	names := make([]string, len(subs))
	for i, sub := range subs {
		names[i] = sub.Name
	}
	m, _, err := s.model(r.Context(), v)
	if err != nil {
		return err
	}
	out, err := s.complete(r.Context(), m, ai.Prompt{
		System: `You turn a person's sentence into one rule of their feed reader. Answer with a JSON object only, no other text:
{"words": [...], "field": "title" | "text" | "author" | "any", "source": "" or one name from the list, "action": "read" | "save" | "label", "label": ""}
"words" are the words or short phrases that make an article match (any of them); add the obvious forms and translations a person would mean.
"read" marks matching articles read, "save" saves them, "label" gives them the label in "label".
If the sentence is not a rule, answer {"words": []}.`,
		Data:  "Sources: " + html.EscapeString(strings.Join(names, "; ")),
		Ask:   "Sentence: " + in.Text,
		Quick: true,
		Task:  ai.TaskRule,
	})
	if err != nil {
		return err
	}
	var draft struct {
		Words  []string `json:"words"`
		Field  string   `json:"field"`
		Source string   `json:"source"`
		Action string   `json:"action"`
		Label  string   `json:"label"`
	}
	start, end := strings.Index(out, "{"), strings.LastIndex(out, "}")
	if start < 0 || end < start || json.Unmarshal([]byte(out[start:end+1]), &draft) != nil {
		return errNoRule
	}
	rule := store.Rule{Field: draft.Field, Words: draft.Words, Action: draft.Action, Label: draft.Label}
	for _, sub := range subs {
		if draft.Source != "" && strings.EqualFold(sub.Name, draft.Source) {
			rule.SourceID = sub.ID
		}
	}
	if err := rule.Check(); err != nil {
		return errNoRule
	}
	s.answer(w, http.StatusOK, map[string]any{"rule": rule})
	return nil
}
