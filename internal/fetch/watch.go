package fetch

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/diff"
	"github.com/OpenTodoApp/OpenTodoRead/internal/feed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// A page watched for what changes in it (OpenSpec: sources, "Watching a page for changes"). What it said is kept as text;
// when it says something else it is asked for once more, at once, and only what both answers have counts: suggestions,
// advertisements and codes made for each request do not. Each change becomes an article of the source.

const (
	watchAccept = "text/html,application/xhtml+xml;q=0.9,*/*;q=0.1"
	// betweenLooks is how long after the first look the second one is.
	betweenLooks = 2 * time.Second
	// fewLines is how many lines a page must have had for "nearly all of it is different" to mean something.
	fewLines = 5
	// shortLine is how long a line may be, in characters, to be in the title of its change whole, before and after.
	shortLine = 60
	// mostChanges is how many changed paragraphs an article shows.
	mostChanges = 60
	// nearWords is how much is shown of what stayed, beside what changed.
	nearWords = 120
)

// Look is a page read to be watched.
type Look struct {
	URL, Title string
	Page       *feed.Watched
	Proxy      bool
	answer     *outbound.Answer
}

// LookAt reads the page at an address a person gave, to watch it; like Find, through the owner's proxy when it does not
// answer directly.
func (f *Fetcher) LookAt(ctx context.Context, address string, login *outbound.Login) (*Look, error) {
	address = strings.TrimSpace(address)
	if !strings.Contains(address, "://") {
		address = "https://" + address
	}
	u, err := url.Parse(address)
	if err != nil || u.Hostname() == "" {
		return nil, ErrNoAddress
	}
	u.Fragment, u.RawFragment = "", ""
	look, err := f.lookAt(ctx, u.String(), login, false)
	var asks *LoginError
	if err == nil || !f.Client.HasProxy() || ctx.Err() != nil || errors.Is(err, outbound.ErrRefused) || errors.Is(err, feed.ErrNoText) || errors.As(err, &asks) {
		return look, err
	}
	return f.lookAt(ctx, u.String(), login, true)
}

func (f *Fetcher) lookAt(ctx context.Context, address string, login *outbound.Login, proxy bool) (*Look, error) {
	a, err := f.Client.Get(ctx, outbound.Request{URL: address, Accept: watchAccept, Proxy: proxy, Login: login, Limit: watchLimit})
	if err != nil {
		return nil, err
	}
	if err := asksLogin(a, login); err != nil {
		return nil, err
	}
	if a.Status != 200 {
		return nil, statusError{a.Status, a.URL}
	}
	page, err := readWatched(a)
	if err != nil {
		return nil, err
	}
	return &Look{URL: a.URL.String(), Title: titleOr(page.Title, a.URL), Page: page, Proxy: proxy, answer: a}, nil
}

// watchLimit is the longest page watched.
const watchLimit = 8 << 20

func readWatched(a *outbound.Answer) (*feed.Watched, error) {
	kind := strings.ToLower(a.ContentType)
	if kind != "" && !strings.Contains(kind, "html") && !strings.Contains(kind, "text/plain") {
		return nil, feed.ErrNoText
	}
	return feed.ReadWatched(a.Body, a.ContentType, a.URL)
}

// Watch keeps what a part of a page says as what later looks are compared with. what is what was just read of it.
func (f *Fetcher) Watch(ctx context.Context, src *store.Source, look *Look, login *outbound.Login) error {
	first := look.Page.Text(src.Watch)
	again, err := f.secondLook(ctx, src, login)
	if err != nil { // one look is enough to begin with
		again = first
	}
	src.Title, src.SiteURL = look.Title, look.URL
	src.ETag, src.LastModified = look.answer.ETag, look.answer.LastModified
	return f.Store.KeepWatched(ctx, src.ID, store.WatchedText{Text: diff.Both(first, again, keyOf(src.Watch))}, f.Now())
}

// secondLook reads the watched part of a page once more, a moment later.
func (f *Fetcher) secondLook(ctx context.Context, src *store.Source, login *outbound.Login) (string, error) {
	wait := time.NewTimer(f.lookWait())
	defer wait.Stop()
	select {
	case <-wait.C:
	case <-ctx.Done():
		return "", ctx.Err()
	}
	look, err := f.lookAt(ctx, src.URL, login, src.Proxy)
	if err != nil {
		return "", err
	}
	return look.Page.Text(src.Watch), nil
}

func (f *Fetcher) lookWait() time.Duration {
	if f.LookWait != 0 {
		return f.LookWait
	}
	return betweenLooks
}

// watched compares a page with what it said before, and makes an article of what changed.
func (f *Fetcher) watched(ctx context.Context, src *store.Source, a *outbound.Answer, login *outbound.Login) error {
	page, err := readWatched(a)
	if err != nil {
		return err
	}
	was, err := f.Store.Watched(ctx, src.ID)
	if errors.Is(err, store.ErrNotFound) { // followed from a list: this is the first look
		src.Title = titleOr(page.Title, a.URL)
		return f.Watch(ctx, src, &Look{URL: a.URL.String(), Title: src.Title, Page: page, answer: a}, login)
	} else if err != nil {
		return err
	}
	src.Title = titleOr(page.Title, a.URL)
	key := keyOf(src.Watch)
	now := page.Text(src.Watch)
	if now == "" && was.Text != "" && src.Watch != feed.WatchPage && src.Watch != feed.WatchPrice {
		// The same words in another place of the page: the page was rebuilt, and nothing changed.
		if name := page.Again(was.Text); name != "" {
			f.Log.Info("page changed shape", "source", src.URL, "was", src.Watch, "now", name)
			src.Watch, now = name, was.Text
			if err := f.Store.MoveWatch(ctx, src.ID, name); err != nil {
				return err
			}
		}
	}
	settle := func(w store.WatchedText) error {
		src.ETag, src.LastModified = a.ETag, a.LastModified
		return f.Store.KeepWatched(ctx, src.ID, w, f.Now())
	}
	if len(changes(was.Text, now, key)) == 0 {
		return settle(store.WatchedText{Text: now}) // in the order it has now
	}
	again, err := f.secondLook(ctx, src, login)
	if err != nil {
		return err
	}
	now = diff.Both(now, again, key)
	found := changes(was.Text, now, key)
	if len(found) == 0 {
		return settle(store.WatchedText{Text: now}) // in the order it has now
	}
	if !was.Doubt && doubtful(was.Text, now, key) {
		// A notice of works, a wall against robots, a page half written: it is believed when it is still so next time,
		// which is why the next look must not hear "not modified".
		src.ETag, src.LastModified = "", ""
		return f.Store.KeepWatched(ctx, src.ID, store.WatchedText{Text: was.Text, Doubt: true}, f.Now())
	}
	if err := f.keepChange(ctx, src, a.URL.String(), found); err != nil {
		return err
	}
	return settle(store.WatchedText{Text: now})
}

// doubtful says whether so much of a text went that something may be wrong with the page.
func doubtful(was, now string, key func(string) string) bool {
	if now == "" {
		return true
	}
	lines := strings.Count(was, "\n") + 1
	if lines < fewLines {
		return false
	}
	same := diff.Both(was, now, key)
	return same == "" || (strings.Count(same, "\n")+1)*5 < lines
}

// changes are the paragraphs that differ, without those that only moved. A short line in the place of another is what that
// one became, also when they have no word in common: "Sold out", "In stock".
func changes(was, now string, key func(string) string) []diff.Paragraph {
	in := func(text string) map[string]bool {
		all := map[string]bool{}
		for l := range strings.SplitSeq(text, "\n") {
			all[key(l)] = true
		}
		return all
	}
	before, after := in(was), in(now)
	all := slices.DeleteFunc(diff.By(was, now, key), func(p diff.Paragraph) bool {
		return only(p, diff.Removed) && after[key(p.Parts[0].Text)] || only(p, diff.Added) && before[key(p.Parts[0].Text)]
	})
	var out []diff.Paragraph
	for i := 0; i < len(all); i++ {
		p := all[i]
		if i+1 < len(all) && only(p, diff.Removed) && only(all[i+1], diff.Added) && all[i+1].Same == 0 &&
			(i == 0 || p.Same > 0 || !only(all[i-1], diff.Removed)) && (i+2 == len(all) || all[i+2].Same > 0 || !only(all[i+2], diff.Added)) &&
			short(p.Parts[0].Text) && short(all[i+1].Parts[0].Text) {
			p.Parts = append(slices.Clone(p.Parts), all[i+1].Parts[0])
			i++
		}
		out = append(out, p)
	}
	return out
}

// only says whether a paragraph is all new, or all gone.
func only(p diff.Paragraph, change string) bool {
	return len(p.Parts) == 1 && p.Parts[0].Change == change
}

func short(s string) bool { return utf8.RuneCountInString(s) <= shortLine }

// keepChange makes an article of what changed.
func (f *Fetcher) keepChange(ctx context.Context, src *store.Source, address string, found []diff.Paragraph) error {
	var body strings.Builder
	var words []string
	for i, p := range found {
		if i == mostChanges {
			body.WriteString("<p>…</p>")
			break
		}
		body.WriteString("<p>")
		for j, part := range p.Parts {
			text := html.EscapeString(part.Text)
			switch part.Change {
			case diff.Removed:
				text = "<del>" + text + "</del>"
				if j+1 < len(p.Parts) && p.Parts[j+1].Change == diff.Added {
					text += " "
				}
			case diff.Added:
				text = "<ins>" + text + "</ins>"
			default:
				text = html.EscapeString(near(part.Text, j > 0, j < len(p.Parts)-1))
			}
			body.WriteString(text)
		}
		body.WriteString("</p>")
		words = append(words, inWords(p))
	}
	first := headline(found)
	title := words[first]
	rest := slices.Delete(slices.Clone(words), first, first+1)
	u, _ := url.Parse(address)
	safe, text := content.Clean(body.String(), u, f.Signer)
	added, err := f.Store.AddItems(ctx, src.ID, []store.NewItem{{GUID: fmt.Sprintf("change:%d", f.Now().UnixNano()), URL: address, Title: content.Shorten(title, 200),
		Content: safe, Summary: content.Shorten(strings.Join(rest, " · "), 280), Text: text}}, f.Now())
	f.Observe.Added(added)
	if added > 0 && err == nil && f.Added != nil {
		f.Added()
	}
	return err
}

// headline is the change that says most in a title: a price, then a line that became another, then a new one.
func headline(found []diff.Paragraph) int {
	best, most := 0, -1
	for i, p := range found[:min(len(found), mostChanges)] {
		was, now := sides(p)
		n := 0
		switch {
		case was != "" && now != "" && priced.MatchString(was) && priced.MatchString(now):
			n = 3
		case was != "" && now != "":
			n = 2
		case now != "":
			n = 1
		}
		if n > most {
			best, most = i, n
		}
	}
	return best
}

// priced is a text with a price in it.
var priced = regexp.MustCompile(`[€$£¥₹₴₽]\s?\d|\d\s?([€$£¥₹₴₽]|(EUR|USD|GBP|CHF)\b)`)

func sides(p diff.Paragraph) (was, now string) {
	for _, part := range p.Parts {
		if part.Change != diff.Added {
			was += part.Text
		}
		if part.Change != diff.Removed {
			now += part.Text
		}
	}
	if len(p.Parts) == 1 && p.Parts[0].Change == diff.Added {
		was = ""
	} else if len(p.Parts) == 1 && p.Parts[0].Change == diff.Removed {
		now = ""
	}
	return strings.TrimSpace(was), strings.TrimSpace(now)
}

// inWords is a change on one line without any word of a language: what it was and what it is, or what came, or what went.
func inWords(p diff.Paragraph) string {
	was, now := sides(p)
	switch {
	case now == "":
		return "− " + was
	case was == "":
		return now
	case short(was) && short(now):
		return was + " → " + now
	}
	return now
}

// near keeps, of a long text that stayed, the words next to those that changed.
func near(s string, before, after bool) string {
	r := []rune(s)
	if len(r) <= 3*nearWords {
		return s
	}
	start, end := "", ""
	if before {
		start = strings.TrimRightFunc(string(r[:nearWords]), func(c rune) bool { return !unicode.IsSpace(c) })
	}
	if after {
		end = strings.TrimLeftFunc(string(r[len(r)-nearWords:]), func(c rune) bool { return !unicode.IsSpace(c) })
	}
	return start + "…" + end
}

// keyOf is how the lines of a watched part are compared. In a whole page, what only tells how long ago or how many times
// is not a change; in a part the person chose, everything is.
func keyOf(watch string) func(string) string {
	if watch != feed.WatchPage {
		return func(line string) string { return strings.Join(strings.Fields(line), " ") }
	}
	return func(line string) string {
		line = strings.Join(strings.Fields(line), " ")
		if len(line) > 400 || !strings.ContainsFunc(line, unicode.IsDigit) {
			return line
		}
		if len(line) <= 90 && updated.MatchString(line) {
			return "" // left out
		}
		line = ago.ReplaceAllString(line, "~")
		if counted.MatchString(line) && !priced.MatchString(line) { // "98% of 1,204 reviews (1,204)": every number of it counts them
			line = digits.ReplaceAllString(line, "~")
		}
		return line
	}
}

const units = `(?:s|sec|m|min|h|d|w|seconds?|minutes?|hours?|days?|weeks?|months?|years?|secondi?|minut[oi]|or[ae]|giorn[oi]|settiman[ae]|mes[ei]|ann[oi]|` +
	`sekunden?|minuten?|stunden?|tag(?:en|e)?|wochen?|monat(?:en|e)?|jahr(?:en|e)?|secondes?|heures?|jours?|semaines?|mois|ans?|segundos?|minutos?|horas?|d[ií]as?|semanas?|años?|` +
	`секунд\p{L}*|хвилин\p{L}*|минут\p{L}*|годин\p{L}*|час\p{L}*|дн\p{L}*|день|тиж\p{L}*|недел\p{L}*)`

var (
	ago = regexp.MustCompile(`(?i)(?:\d+\s?` + units + `\.?\s(?:ago|fa|тому|назад)|(?:vor|il y a|hace)\s\d+\s?` + units + `)`)
	// updated is a line that says when the page was written last.
	updated = regexp.MustCompile(`(?i)^(?:last |page |ultim[oa] |dernière |letzte |última )?(?:updated?|modified|refreshed|checked|aggiornat[oa]|aggiornamento|modifica|aktualisiert|aktualisierung|änderung|mise? à jour|modification|actualizad[oa]|actualización|обновлено|оновлено)\b`)
	digits  = regexp.MustCompile(`\d[\d.,]*`)
	counted = regexp.MustCompile(`(?i)\d[\d.,\s]*[kmb]?\+?\s(?:user |customer )?(?:reviews?|ratings?|recension[ei]|bewertungen|avis|reseñas|views?|visits?|visitors?|comments?|likes?|shares?|followers?|downloads?|reads?|people|stars?|forks?|votes?|points?|` +
		`visualizzazion[ei]|visit[ae]|comment[oi]|mi piace|condivision[ei]|person[ae]|vot[oi]|aufrufe|kommentare?|vues?|commentaires?|visitas?|comentarios?|` +
		`просмотр\p{L}*|перегляд\p{L}*|комментари\p{L}*|коментар\p{L}*)`)
)
