package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

const (
	summaryPromptSetting = "summary_prompt"
	maxSummaryPrompt     = 2000
)

// readsSummaryPrompt is what the AI is told for a summary until the person says otherwise.
const readsSummaryPrompt = "You summarise one article for a busy reader: one opening sentence with the heart of it, an " +
	"empty line, then three to five short points with what is new, what is claimed and by whom, and numbers that " +
	"matter. Put each point on its own line starting with “- ”, and the few words that matter most in each in " +
	"**bold**. No headings."

var errSummaryPrompt = &failure{http.StatusBadRequest, "summary_prompt", "Write instructions of up to 2,000 characters."}

// summaryPrompt is the person's instructions for summaries; empty means Read's own.
type summaryPrompt string

func (p summaryPrompt) text() string {
	if p == "" {
		return readsSummaryPrompt
	}
	return string(p)
}

// summaryLanguages are those a summary can be asked for in by name, and how the AI is told. They are apart from
// languageName, the languages Read itself speaks. Nothing a caller writes reaches the prompt.
var summaryLanguages = map[string]string{
	"en":       "Write in English",
	"it":       "Write in Italian",
	"uk":       "Write in Ukrainian",
	"original": "Write in the language most of the article is in, without translating it",
}

var errSummaryLanguage = &failure{http.StatusBadRequest, "language", "Choose en, it, uk or original."}

// summaryRules hold whatever the instructions say. The rule that the article is material is added to every prompt (ai.Guard).
const summaryRules = "\n\nWrite light Markdown without links, images, tables or code, and nothing before or after the summary. "

// system is the whole prompt in language l of the app: the instructions, then the rules.
func (p summaryPrompt) system(l string) string {
	return p.text() + summaryRules + "Write in " + languageName[l] + ", unless the instructions above name another language."
}

// systemIn is the whole prompt in a language chosen by name.
func (p summaryPrompt) systemIn(language string) string {
	return p.text() + summaryRules + summaryLanguages[language] + ", even if the instructions above name another language."
}

// keptIn names the summary kept in a language chosen by name. With the person's instructions, which may name a language,
// it is not the one in the language of the app.
func (p summaryPrompt) keptIn(language string) string {
	if p == "" {
		return language
	}
	return "in " + language
}

// mark tells summaries made with these instructions from the others; empty for Read's own.
func (p summaryPrompt) mark() string {
	if p == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(p))
	return hex.EncodeToString(sum[:8])
}

func (s *Server) loadSummaryPrompt(ctx context.Context) (summaryPrompt, error) {
	raw, err := s.Store.Setting(ctx, summaryPromptSetting)
	if errors.Is(err, store.ErrNotFound) {
		return "", nil
	}
	return summaryPrompt(raw), err
}

// saveSummaryPrompt keeps the person's instructions. Read's own are not copied, so a later version can improve them.
func (s *Server) saveSummaryPrompt(ctx context.Context, text string) error {
	text = strings.TrimSpace(text)
	if len([]rune(text)) > maxSummaryPrompt {
		return errSummaryPrompt
	}
	if text == "" || text == readsSummaryPrompt {
		return s.Store.DeleteSetting(ctx, summaryPromptSetting)
	}
	return s.Store.SetSetting(ctx, summaryPromptSetting, []byte(text))
}

// summaryPromptView is the instructions in use, and Read's own beside them.
type summaryPromptView struct {
	Prompt  string `json:"prompt"`
	Default string `json:"default"`
	Custom  bool   `json:"custom"`
}

func (s *Server) viewSummaryPrompt(ctx context.Context) (summaryPromptView, error) {
	p, err := s.loadSummaryPrompt(ctx)
	return summaryPromptView{Prompt: p.text(), Default: readsSummaryPrompt, Custom: p != ""}, err
}

func (s *Server) getSummaryPrompt(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	view, err := s.viewSummaryPrompt(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, view)
	return nil
}

func (s *Server) putSummaryPrompt(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Prompt string `json:"prompt"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.saveSummaryPrompt(r.Context(), in.Prompt); err != nil {
		return err
	}
	return s.getSummaryPrompt(w, r, v)
}
