package server

import (
	"context"
	"encoding/json"
	"errors"
	"html"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/ai"
	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/embed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

func (s *Server) aiRoutes() {
	s.handle("GET /api/v1/ai", signedIn, s.aiConfig)
	s.handle("PUT /api/v1/ai", signedIn.demoDenied().humansOnly(), s.setAIConfig)
	s.handle("DELETE /api/v1/ai", signedIn.demoDenied().humansOnly(), s.deleteAIConfig)
	s.handle("POST /api/v1/ai/test", signedIn.demoDenied().humansOnly(), s.testAI)
	s.handle("POST /api/v1/ai/try", signedIn.demoDenied().humansOnly(), s.tryAI)
	s.handle("POST /api/v1/ask", signedIn, s.ask)
	s.handle("POST /api/v1/items/{id}/summary", signedIn, s.summary)
	s.handle("POST /api/v1/rules/draft", signedIn, s.draftRule)
}

const aiSetting = "ai"

var (
	errNoAI      = &failure{http.StatusConflict, "no_ai", "No AI is set up on this server. Set one up in Settings."}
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
		return ai.Config{Provider: ai.Demo, Model: ai.Demo, Tag: true, Collect: true}, true, nil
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
	// The keys are not in the database but in their own file (store.AIKeys).
	if c.Key, c.EmbedKey, err = s.Store.AIKeys(); err != nil {
		return c, false, err
	}
	return c, c.Check() == nil, nil
}

// model is the configured model, counting one use by v against the limit.
func (s *Server) model(ctx context.Context, v *visitor) (*ai.Model, ai.Config, error) {
	c, ok, err := s.loadAI(ctx)
	if err != nil {
		return nil, c, err
	}
	if !ok {
		return nil, c, errNoAI
	}
	if !s.aiLimit.allow("ai", s.Now()) {
		return nil, c, errAILimit
	}
	m, err := s.newModel(c)
	return m, c, err
}

// newModel makes the model of c; every request to it is counted.
func (s *Server) newModel(c ai.Config) (*ai.Model, error) {
	return ai.New(c, s.ModelHTTP, s.usedModel)
}

func (s *Server) complete(ctx context.Context, m *ai.Model, p ai.Prompt) (string, error) {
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
	Collect  bool   `json:"collect"`
	// Embed names what makes the vectors of articles (GET /api/v1/search says more).
	Embed       string `json:"embed"`
	EmbedURL    string `json:"embedUrl,omitempty"`
	HasEmbedKey bool   `json:"hasEmbedKey,omitempty"`
}

func (s *Server) aiConfig(w http.ResponseWriter, r *http.Request, v *visitor) error {
	c, ok, err := s.loadAI(r.Context())
	if err != nil {
		return err
	}
	view := aiView{Provider: c.Provider, Model: c.Model, Ready: ok, Tag: ok && c.Tag, Collect: ok && c.Collect}
	if !s.Demo {
		view.BaseURL, view.HasKey = c.BaseURL, c.Key != ""
	}
	if err := s.embedView(r.Context(), &view, !s.Demo); err != nil {
		return err
	}
	s.answer(w, http.StatusOK, view)
	return nil
}

// aiInput is the configuration the owner sends. A key left out keeps the one saved; an empty key removes it.
type aiInput struct {
	ai.Config
	Key      *string `json:"key"`
	EmbedKey *string `json:"embedKey"`
}

// config is the configuration in, with the keys it left out taken from old. The chat key is kept only for the same
// provider, and the embedding key only for the same embedding address.
func (in aiInput) config(old ai.Config) (ai.Config, error) {
	c := in.Config
	c.Key, c.EmbedKey = "", ""
	switch {
	case in.Key != nil:
		c.Key = *in.Key
	case c.Provider == old.Provider:
		c.Key = old.Key
	}
	switch {
	case in.EmbedKey != nil:
		c.EmbedKey = *in.EmbedKey
	case strings.TrimRight(strings.TrimSpace(c.EmbedURL), "/") == old.EmbedURL:
		c.EmbedKey = old.EmbedKey
	}
	if err := c.Check(); err != nil {
		return c, &failure{http.StatusBadRequest, "ai_config", configProblem(err)}
	}
	return c, nil
}

// configProblem says what is wrong with a configuration, in the words of Check.
func configProblem(err error) string {
	msg := strings.TrimPrefix(err.Error(), ai.ErrConfig.Error()+": ")
	return strings.ToUpper(msg[:1]) + msg[1:] + "."
}

func (s *Server) setAIConfig(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in aiInput
	if err := read(r, &in); err != nil {
		return err
	}
	old, err := s.aiAndEmbed(r.Context())
	if err != nil {
		return err
	}
	c, err := in.config(old)
	if err != nil {
		return err
	}
	if c.EmbedModel != "" && (c.EmbedModel != old.EmbedModel || c.EmbedConfig().URL != old.EmbedURL || c.EmbedKey != old.EmbedKey) {
		// An embedding model sent here, as before the search model had a setting of its own, is chosen there.
		if err := s.saveSearch(r.Context(), searchConfig{Use: useExternal, URL: c.EmbedConfig().URL, Model: c.EmbedModel, Key: c.EmbedConfig().Key}); err != nil {
			return err
		}
	} else if err := s.keepSearch(r.Context()); err != nil {
		return err
	}
	c.EmbedModel, c.EmbedURL, c.EmbedKey = "", "", ""
	if err := s.saveAI(r.Context(), c); err != nil {
		return err
	}
	view := aiView{Provider: c.Provider, BaseURL: c.BaseURL, Model: c.Model, HasKey: c.Key != "", Ready: true, Tag: c.Tag, Collect: c.Collect}
	if err := s.embedView(r.Context(), &view, true); err != nil {
		return err
	}
	s.answer(w, http.StatusOK, view)
	s.wakeTagger()
	s.wakeVectors()
	return nil
}

// tried is what trying a configuration found: whether the model answers, and whether the embedding model makes
// vectors, each with what it said or what went wrong.
type tried struct {
	OK      bool   `json:"ok"`
	Model   string `json:"model"`
	Answer  string `json:"answer,omitempty"`
	Dims    int    `json:"dims,omitempty"`
	Problem string `json:"problem,omitempty"`
	// Why, when it is known: key (refused), model (not found), limit (too many requests or no credit), unreachable.
	Why string `json:"why,omitempty"`
}

// failed fills in what went wrong, and why when the error says it.
func (t *tried) failed(err error) {
	t.Problem = content.Shorten(err.Error(), 300)
	msg := err.Error()
	switch {
	case strings.Contains(msg, "answered 401"), strings.Contains(msg, "answered 403"):
		t.Why = "key"
	case strings.Contains(msg, "answered 404"):
		t.Why = "model"
	case strings.Contains(msg, "answered 429"), strings.Contains(msg, "answered 402"):
		t.Why = "limit"
	case strings.Contains(msg, "connection refused"), strings.Contains(msg, "no such host"), strings.Contains(msg, "timeout"),
		strings.Contains(msg, "deadline exceeded"), strings.Contains(msg, "not allowed"):
		t.Why = "unreachable"
	}
}

// tryAI tries the configuration on screen, saved or not, without saving it: the model, and the embedding model when
// one is named. A key left out is the saved one.
func (s *Server) tryAI(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in aiInput
	if err := read(r, &in); err != nil {
		return err
	}
	old, err := s.aiAndEmbed(r.Context())
	if err != nil {
		return err
	}
	c, err := in.config(old)
	if err != nil {
		return err
	}
	if !s.aiLimit.allow("ai", s.Now()) {
		return errAILimit
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
	defer cancel()
	out := map[string]tried{}
	chat := tried{Model: c.Model}
	if m, err := s.newModel(c); err != nil {
		chat.failed(err)
	} else if answer, err := m.Complete(ctx, ai.Prompt{System: "You check that a connection works.", Ask: "Answer with the word OK.", Quick: true, Task: ai.TaskTest}); err != nil {
		chat.failed(err)
	} else {
		chat.OK, chat.Answer = true, content.Shorten(answer, 200)
	}
	out["chat"] = chat
	if c.EmbedModel != "" {
		vec := tried{Model: c.EmbedModel}
		if e, err := embed.NewRemote(c.EmbedConfig(), s.ModelHTTP); err != nil {
			vec.failed(err)
		} else if got, err := e.Embed(ctx, []string{"OpenTodo Read"}); err != nil {
			vec.failed(err)
		} else {
			vec.OK, vec.Dims = true, len(got[0])
		}
		out["embed"] = vec
	}
	s.answer(w, http.StatusOK, out)
	return nil
}

// aiAndEmbed is the AI's configuration with the external search model as its embedding model: these routes still
// take it, as before the search model had a setting of its own (searchmodel.go).
func (s *Server) aiAndEmbed(ctx context.Context) (ai.Config, error) {
	c, _, err := s.loadAI(ctx)
	if err != nil {
		return c, err
	}
	search, err := s.loadSearch(ctx)
	if err != nil {
		return c, err
	}
	c.EmbedModel, c.EmbedURL, c.EmbedKey = "", "", ""
	if search.Use == useExternal {
		c.EmbedModel, c.EmbedURL, c.EmbedKey = search.Model, search.URL, search.Key
	}
	return c, nil
}

// embedView says in view what makes the vectors: the external model's name, or builtin, or words. Its address
// is told only when asked for, never on the demo.
func (s *Server) embedView(ctx context.Context, view *aiView, address bool) error {
	c, err := s.loadSearch(ctx)
	if err != nil {
		return err
	}
	view.Embed = c.Use
	if c.Use == useExternal {
		view.Embed = c.Model
		if address {
			view.EmbedURL, view.HasEmbedKey = c.URL, c.Key != ""
		}
	}
	return nil
}

// saveAI keeps a configuration: the keys in their file, the rest in the database.
func (s *Server) saveAI(ctx context.Context, c ai.Config) error {
	if err := s.Store.SetAIKey(c.Key); err != nil {
		return err
	}
	c.Key, c.EmbedKey = "", ""
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return s.Store.SetSetting(ctx, aiSetting, raw)
}

func (s *Server) deleteAIConfig(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.keepSearch(r.Context()); err != nil {
		return err
	}
	if err := s.Store.DeleteSetting(r.Context(), aiSetting); err != nil {
		return err
	}
	if err := s.Store.SetAIKey(""); err != nil {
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
	answer, used, err := s.askFollowed(r.Context(), v, in.Question, in.Lang)
	if err != nil {
		return err
	}
	s.note(r.Context(), store.ActAsk, v.via(r), 1, 0)
	s.answer(w, http.StatusOK, map[string]any{"answer": answer, "sources": used})
	return nil
}

// askFollowed answers a question from the articles a person follows, listing only the articles it cites.
func (s *Server) askFollowed(ctx context.Context, v *visitor, question, language string) (string, []source, error) {
	question = strings.TrimSpace(question)
	if question == "" || len([]rune(question)) > 500 {
		return "", nil, errQuestion
	}
	m, _, err := s.model(ctx, v)
	if err != nil {
		return "", nil, err
	}
	found, err := s.material(ctx, question, 12)
	if err != nil {
		return "", nil, err
	}
	if len(found) == 0 {
		return "", nil, errNoMatter
	}
	var data strings.Builder
	sources := make([]source, len(found))
	for i, it := range found {
		sources[i] = source{N: i + 1, ID: it.ID, Title: it.Title, Source: it.SourceName, URL: it.URL}
		text := content.Text(it.Content, 3000)
		if text == "" {
			text = it.Summary
		}
		data.WriteString(ai.Article{N: i + 1, Attrs: [][2]string{{"source", it.SourceName}, {"date", it.Published.UTC().Format("2006-01-02")}},
			Title: it.Title, Text: text}.String())
	}
	answer, err := s.complete(ctx, m, ai.Prompt{
		System: "You answer questions about the articles a person follows in their feed reader, using only the " +
			"articles given. Cite every claim with the number of its article in square brackets, such as [2]. If the " +
			"articles do not answer the question, say so in one sentence. Be brief: a few short paragraphs at most, " +
			"plain text without headings. Answer in " + languageName[lang(language)] + ".",
		Data: data.String(),
		Ask:  "Question: " + question,
		Task: ai.TaskAsk,
	})
	if err != nil {
		return "", nil, err
	}
	// Only the articles the answer cites are listed, in the order they were numbered.
	cited := map[int]bool{}
	for _, m := range citation.FindAllStringSubmatch(answer, -1) {
		n, _ := strconv.Atoi(m[1])
		cited[n] = true
	}
	used := []source{}
	for _, src := range sources {
		if cited[src.N] {
			used = append(used, src)
		}
	}
	return answer, used, nil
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
	out, err := s.summaryOf(r.Context(), v, id, in.Lang)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]string{"summary": out})
	return nil
}

// summaryOf is a short summary of an article, made by the AI once per language and kept.
func (s *Server) summaryOf(ctx context.Context, v *visitor, id int64, language string) (string, error) {
	l := lang(language)
	it, err := s.Store.Item(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return "", errNotFound
	} else if err != nil {
		return "", err
	}
	if text, err := s.Store.Summary(ctx, id, l); err == nil {
		return text, nil
	} else if !errors.Is(err, store.ErrNotFound) {
		return "", err
	}
	m, c, err := s.model(ctx, v)
	if err != nil {
		return "", err
	}
	text := s.articleText(ctx, it, 20000)
	out, err := s.complete(ctx, m, ai.Prompt{
		System: "You summarise one article for a busy reader: one opening sentence with the heart of it, an " +
			"empty line, then three to five short points with what is new, what is claimed and by whom, and numbers " +
			"that matter. Write light Markdown: each point on its own line starting with “- ”, and the few words that " +
			"matter most in each in **bold**. No headings, links, images, tables or code, and nothing before or after " +
			"the summary. Write in " + languageName[l] + ".",
		Data:  ai.Article{Title: it.Title, Text: text}.String(),
		Ask:   "Summarise the article.",
		Quick: true,
		Task:  ai.TaskSummary,
	})
	if err != nil {
		return "", err
	}
	if err := s.Store.SetSummary(ctx, id, l, out, c.Model, s.Now()); err != nil {
		return "", err
	}
	return out, nil
}

// shortText is the length under which the text a feed gave is taken as missing: nothing, or only its first lines.
const shortText = 500

// articleText is the text of an article, up to max characters, for the AI: what its feed gave or, when that is missing
// or only a few lines, the article read from its page, whichever says more.
func (s *Server) articleText(ctx context.Context, it *store.Item, max int) string {
	text := content.Text(it.Content, max)
	if text == "" {
		text = it.Summary
	}
	if utf8.RuneCountInString(text) >= shortText {
		return text
	}
	if page := s.pageText(ctx, it.URL, max); utf8.RuneCountInString(page) > utf8.RuneCountInString(text) {
		return page
	}
	return text
}

// pageText is the text of the article at address, read through outbound like a source: empty when it cannot be
// read. The demo reaches no one.
func (s *Server) pageText(ctx context.Context, address string, max int) string {
	u, err := url.Parse(address)
	if s.Demo || address == "" || err != nil || s.Client.Check(u) != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	a, err := s.Client.Get(ctx, outbound.Request{URL: u.String(), Accept: "text/html,application/xhtml+xml;q=0.9", Limit: 4 << 20})
	if err != nil {
		s.Log.Info("article page", "err", err)
		return ""
	}
	kind, _, _ := mime.ParseMediaType(a.ContentType)
	if a.Status != http.StatusOK || (kind != "" && kind != "text/html" && kind != "application/xhtml+xml") {
		return ""
	}
	return content.Page(a.Body, a.ContentType, max)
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
	subs, err := s.Store.Subscriptions(r.Context(), s.Now())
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
