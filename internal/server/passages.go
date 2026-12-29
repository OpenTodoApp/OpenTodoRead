package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/ai"
	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// What the AI does with a text while it is read: words of it explained, translated or asked about, and the whole of it
// translated (OpenSpec: assistant, "Words of a text", "An article in another language").
const (
	mostQuote   = 4000
	aroundQuote = 2000 // characters on each side that the model sees
	// mostTranslated is the longest text translated whole; of a book one selects a passage.
	mostTranslated = 60_000
	// translatedAt is about how many characters go in one request to the model, and translatedOnce how many requests
	// answer one of the person's: some minutes of work are several of theirs, each kept.
	translatedAt   = 5000
	translatedOnce = 4
)

var (
	errPassage   = &failure{http.StatusBadRequest, "passage", "Give the words of an article or of something kept, up to 4,000 characters, and do as explain, translate, or ask with a question of up to 500."}
	errLongToTry = &failure{http.StatusUnprocessableEntity, "too_long", "This text is too long to translate whole. Select a passage to translate it."}
	errNoWords   = &failure{http.StatusUnprocessableEntity, "no_text", "There is no text to translate."}
)

func (s *Server) passageRoutes() {
	s.handle("POST /api/v1/passage", signedIn, s.patiently(s.askPassage))
	s.handle("POST /api/v1/items/{id}/translation", signedIn, s.patiently(s.translation))
}

type passageAsk struct {
	Item     int64  `json:"item"`
	Kept     int64  `json:"kept"`
	Quote    string `json:"quote"`
	Do       string `json:"do"`
	Question string `json:"question"`
	Lang     string `json:"lang"`
}

func (s *Server) askPassage(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in passageAsk
	if err := read(r, &in); err != nil {
		return err
	}
	text, err := s.passage(r.Context(), v, in)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]string{"text": text})
	return nil
}

// passage asks the model about words of a text, with those around them so that it knows what they mean there.
func (s *Server) passage(ctx context.Context, v *visitor, in passageAsk) (string, error) {
	quote, question := strings.Join(strings.Fields(in.Quote), " "), strings.TrimSpace(in.Question)
	if quote == "" || utf8.RuneCountInString(quote) > mostQuote || (in.Item == 0) == (in.Kept == 0) {
		return "", errPassage
	}
	to := languageName[lang(in.Lang)]
	system := "A person is reading an article and selected some words of it, given in <selected>. "
	ask := ""
	switch in.Do {
	case "", "explain":
		system += "Explain what they mean there, for someone who does not know the subject: what a term, a name or a reference is, what the sentence says in plain words. " +
			"Two or three short sentences. If you are not sure, say so."
		ask = "Explain the selected words."
	case "translate":
		l, err := target(in.Lang)
		if err != nil {
			return "", err
		}
		to = languages[l]
		system += "Translate them into " + to + " as they are meant there. Give only the translation."
		ask = "Translate the selected words."
	case "ask":
		if question == "" || utf8.RuneCountInString(question) > 500 {
			return "", errPassage
		}
		system += "Answer the person's question about them, from the text when it says so; when you add what the text does not say, tell which is which. A few short sentences."
		ask = "Question: " + question
	default:
		return "", errPassage
	}
	var title, whole string
	var err error
	if in.Item != 0 {
		var it *store.Item
		if it, err = s.Store.Item(ctx, in.Item); err == nil {
			title, whole = it.Title, it.Content
		}
	} else {
		var k *store.Kept
		if k, err = s.Store.KeptOne(ctx, in.Kept); err == nil {
			title, whole = k.Title, k.Content
		}
	}
	if errors.Is(err, store.ErrNotFound) {
		return "", errNotFound
	} else if err != nil {
		return "", err
	}
	m, _, err := s.model(ctx, v)
	if err != nil {
		return "", err
	}
	return s.complete(ctx, m, ai.Prompt{
		System: system + " Plain text without headings or lists, in " + to + ".",
		Data:   ai.Article{Title: title, Text: around(content.Text(whole, content.MaxText), quote)}.String() + "\n<selected>" + html.EscapeString(quote) + "</selected>",
		Ask:    ask,
		Quick:  true,
		Task:   ai.TaskPassage,
	})
}

// around is the part of a text with quote in it; its beginning when it is not there.
func around(text, quote string) string {
	text = strings.Join(strings.Fields(text), " ")
	at := max(strings.Index(text, quote), 0)
	from, to := max(at-aroundQuote, 0), min(at+len(quote)+aroundQuote, len(text))
	return strings.ToValidUTF8(text[from:to], "")
}

// translated is an article in another language, whole when Translated is Total.
type translated struct {
	Title      string `json:"title"`
	Content    string `json:"content"`
	Translated int    `json:"translated"`
	Total      int    `json:"total"`
	By         string `json:"by"`
}

func (s *Server) translation(w http.ResponseWriter, r *http.Request, v *visitor) error {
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
	t, err := s.translate(r.Context(), v, id, in.Lang)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"translation": t})
	return nil
}

// translate goes on translating an article, some requests to the model at a time, and keeps what it has: what is
// paid for once is not asked for again, whoever stops in the middle.
func (s *Server) translate(ctx context.Context, v *visitor, id int64, language string) (*translated, error) {
	l, err := target(language)
	if err != nil {
		return nil, err
	}
	s.translating.Lock() // so that two devices do not pay for the same
	defer s.translating.Unlock()
	it, err := s.wholeItem(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return nil, errNotFound
	} else if err != nil {
		return nil, err
	}
	parts := content.Split(it.Content)
	size := 0
	for _, t := range parts.Texts {
		size += utf8.RuneCountInString(t)
	}
	switch {
	case len(parts.Texts) == 0:
		return nil, errNoWords
	case size > mostTranslated:
		return nil, errLongToTry
	}
	sum := sha256.Sum256([]byte(it.Title + "\x00" + it.Content))
	hash := hex.EncodeToString(sum[:])
	done, err := s.Store.Translation(ctx, id, l)
	if err != nil {
		return nil, err
	}
	if done.TextHash != hash {
		done = &store.Translation{TextHash: hash, Parts: map[int]string{}}
	}
	text := func(i int) string {
		if i < 0 {
			return html.EscapeString(it.Title)
		}
		return parts.Texts[i]
	}
	var asks [][]int
	length := translatedAt
	for i := -1; i < len(parts.Texts); i++ {
		if _, ok := done.Parts[i]; ok {
			continue
		}
		if length+len(text(i)) > translatedAt {
			if len(asks) == translatedOnce {
				break
			}
			asks, length = append(asks, nil), 0
		}
		asks[len(asks)-1], length = append(asks[len(asks)-1], i), length+len(text(i))
	}
	if len(asks) > 0 {
		var wg sync.WaitGroup
		given, errs := make([]map[int]string, len(asks)), make([]error, len(asks))
		for n, which := range asks {
			m, c, err := s.model(ctx, v)
			if err != nil {
				errs[n] = err
				break
			}
			done.Model = c.Model
			wg.Go(func() {
				given[n], errs[n] = s.translateParts(context.WithoutCancel(ctx), m, languages[l], which, text)
			})
		}
		wg.Wait()
		got := false
		for _, g := range given {
			for i, t := range g {
				done.Parts[i], got = t, true
			}
		}
		if !got {
			return nil, errors.Join(errs...)
		}
		// Whoever closed the article meanwhile finds it there.
		if err := s.Store.SetTranslation(context.WithoutCancel(ctx), id, l, done, s.Now()); err != nil {
			return nil, err
		}
	}
	out := &translated{Title: it.Title, Translated: len(done.Parts), Total: len(parts.Texts) + 1, By: done.Model, Content: parts.Join(done.Parts)}
	if t := content.Line(html.UnescapeString(anyTag.ReplaceAllString(done.Parts[-1], "")), 300); t != "" {
		out.Title = t
	}
	return out, nil
}

var (
	anyTag = regexp.MustCompile(`<[^>]*>`)
	oneOf  = regexp.MustCompile(`(?s)<t n="(\d+)">(.*?)</t>`)
)

// translateParts asks the model for some parts. One it forgets stays as it was: asking again and again would cost, and
// not end.
func (s *Server) translateParts(ctx context.Context, m *ai.Model, to string, which []int, text func(int) string) (map[int]string, error) {
	var data strings.Builder
	for n, i := range which {
		fmt.Fprintf(&data, "<t n=\"%d\">%s</t>\n", n+1, text(i))
	}
	out, err := s.complete(ctx, m, ai.Prompt{
		System: "You translate an article into " + to + ", as a careful translator would: faithful, natural, with the same tone. The material is its pieces, in order, " +
			"each as <t n=\"1\">…</t>. Answer with the same pieces, each translated, in the same form and with the same numbers, and nothing else. " +
			"Keep the HTML tags around the words they belong to, with their n as it is, and add none. Leave names, code and what is already in " + to + " as they are.",
		Data: data.String(),
		Ask:  "Translate the pieces into " + to + ".",
		Task: ai.TaskTranslate,
	})
	if err != nil {
		return nil, err
	}
	given := map[int]string{}
	for _, f := range oneOf.FindAllStringSubmatch(out, -1) {
		if n, _ := strconv.Atoi(f[1]); n >= 1 && n <= len(which) {
			given[which[n-1]] = f[2]
		}
	}
	if len(given) == 0 {
		return nil, errAI
	}
	for _, i := range which {
		if _, ok := given[i]; !ok {
			given[i] = text(i)
		}
	}
	return given, nil
}
