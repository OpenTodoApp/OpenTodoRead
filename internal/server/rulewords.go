package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"slices"
	"strings"

	"github.com/OpenTodoApp/OpenTodoRead/internal/ai"
	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
	"github.com/OpenTodoApp/OpenTodoRead/internal/words"
)

// Rules in the person's own words (OpenSpec: ordering, assistant). A sentence becomes a rule of conditions and actions,
// which the person sees before it is kept; and a condition may say what an article is about, which the AI reads each
// article for. Without an AI, neither is there: the other conditions need none.

const (
	// aboutBatch is how many articles the AI reads for a rule in one request, and aboutText how much of each.
	aboutBatch = 20
	aboutText  = 800
	// aboutMost is how many it reads for one rule in a pass.
	aboutMost = 200
)

// rulesPass has the AI read the articles that wait for a rule, and says how many it read.
func (s *Server) rulesPass(ctx context.Context) (int, error) {
	c, ok, err := s.loadAI(ctx)
	if err != nil || !ok {
		return 0, err
	}
	asking, err := s.Store.RulesAsking(ctx, s.Now(), aboutMost)
	if err != nil || len(asking) == 0 {
		return 0, err
	}
	m, err := s.newModel(c)
	if err != nil {
		return 0, err
	}
	done := 0
	var failed error
	for i := range asking {
		a := &asking[i]
		for batch := range slices.Chunk(a.Items, aboutBatch) {
			took, err := s.about(ctx, m, &a.Rule, batch)
			if err != nil {
				if failed != nil || ctx.Err() != nil {
					return done, err // the provider is down or the key is wrong: the articles wait for the next pass
				}
				failed = err // or it trips on something in these articles, which does not hold the others
				continue
			}
			read := make([]int64, len(batch))
			for i, it := range batch {
				read[i] = it.ID
			}
			if _, err := s.Store.SettleAsked(ctx, &a.Rule, read, took, s.Now()); err != nil {
				return done, err
			}
			done += len(batch)
		}
	}
	return done, failed
}

const aboutSystem = `You decide which articles of a feed reader a person's rule takes. The person describes, in their own words, what ` +
	`the articles are about. Judge each article by what it is really about, from its title and the start of its text, not by a word it ` +
	`happens to contain; the description and the articles may be in different languages. When you are not sure, leave the article out. ` +
	`Answer with a JSON array only, no other text: the numbers of the articles that fit, such as [2, 5], or [] when none does.`

// about asks the model which articles of a batch are about what the rule says. When the model declines or answers
// something else, the rule takes none of them: an article is asked about once.
func (s *Server) about(ctx context.Context, m *ai.Model, r *store.Rule, batch []store.ToTag) ([]int64, error) {
	ask := "An article fits when all of this is true:"
	for _, c := range r.When {
		if c.Field == "about" && c.Not {
			ask += fmt.Sprintf("\n- it is not about this: %q", c.Values[0])
		} else if c.Field == "about" {
			ask += fmt.Sprintf("\n- it is about this: %q", c.Values[0])
		}
	}
	var data strings.Builder
	for i, it := range batch {
		data.WriteString(ai.Article{N: i + 1, Title: it.Title, Text: content.Text(it.Content, aboutText)}.String())
	}
	out, err := s.askModel(ctx, m, ai.Prompt{System: aboutSystem, Data: data.String(), Ask: ask, MaxTokens: 4000, Quick: true, Task: ai.TaskAbout})
	if err != nil && !errors.Is(err, ai.ErrDeclined) {
		return nil, err
	}
	var fit []int
	if start, end := strings.Index(out, "["), strings.LastIndex(out, "]"); start < 0 || end < start || json.Unmarshal([]byte(out[start:end+1]), &fit) != nil {
		s.Log.Warn("reading articles for a rule: the model did not answer with a list")
		return nil, nil
	}
	var took []int64
	for _, n := range fit {
		if n >= 1 && n <= len(batch) && !slices.Contains(took, batch[n-1].ID) {
			took = append(took, batch[n-1].ID)
		}
	}
	return took, nil
}

// errRuleAI says that a rule cannot be kept because nobody would read the articles for it.
var errRuleAI = &failure{http.StatusConflict, "no_ai", "A rule on what an article is about needs an AI, and none is set up on this server. Set one up in Settings, or use words."}

// canAsk refuses a rule that needs the AI on a server without one, and one that needs pages on the demo, which reads none.
func (s *Server) canAsk(ctx context.Context, r *store.Rule) error {
	if r.Looks() && s.Demo {
		return errDemo
	}
	if !r.Asks() {
		return nil
	}
	_, ok, err := s.loadAI(ctx)
	if err == nil && !ok {
		return errRuleAI
	}
	return err
}

// readFor has the AI, or who looks at pages, start on the articles that wait for a rule just kept, and says how many it acted on: n, as nothing
// waits for a model here. The demo's pretend one answers at once, and a visitor's Read has no work behind it, so there it
// reads them now.
func (s *Server) readFor(ctx context.Context, r *store.Rule, n int) (int, error) {
	switch {
	case r.Waiting == 0:
	case r.Looks():
		s.wakePages()
		s.wakeTagger()
	case !s.Demo:
		s.wakeTagger()
	default:
		before := r.Hits
		if _, err := s.rulesPass(ctx); err != nil {
			return 0, err
		}
		all, err := s.Store.Rules(ctx)
		if err != nil {
			return 0, err
		}
		if i := slices.IndexFunc(all, func(x store.Rule) bool { return x.ID == r.ID }); i >= 0 {
			*r = all[i]
			n = r.Hits - before
		}
	}
	return n, nil
}

// ruleSeen is what a rule would take.
type ruleSeen struct {
	Matches int        `json:"matches"`
	Total   int        `json:"total"`
	Unread  int        `json:"unread"`
	PerDay  []int      `json:"perDay"`
	Days    int        `json:"days"`
	Items   []itemView `json:"items"`
	// Asks says that the rule needs the AI, which has not read them: Matches are the articles that meet the rest. Asked is
	// how many of those, the newest, it read when it was asked to: then Matches and Items are the ones it took.
	Asks  bool `json:"asks,omitempty"`
	Asked int  `json:"asked,omitempty"`
	// Unseen is how many more meet the rest of a rule on who may read them, and have a page nobody looked at: they are not
	// among Matches. Asked to, Read looks at the newest looksMost of them first.
	Unseen int `json:"unseen,omitempty"`

	sample []store.Item
}

// seeRule says what a rule would match in the last previewDays, before it is kept. With ask, a rule on what articles are
// about has the AI read the newest that meet its other conditions, and one on who may read them has Read look at pages.
func (s *Server) seeRule(ctx context.Context, v *visitor, r *store.Rule, ask bool) (*ruleSeen, error) {
	most := 5
	if ask {
		most = aboutBatch
	}
	seen, err := s.Store.PreviewRule(ctx, r, s.Now(), previewDays, most)
	if err != nil {
		return nil, ruleErr(err)
	}
	if ask && len(seen.Unseen) > 0 && !s.Demo {
		if err := s.lookNow(ctx, seen.Unseen[:min(looksMost, len(seen.Unseen))]); err != nil {
			return nil, err
		}
		if seen, err = s.Store.PreviewRule(ctx, r, s.Now(), previewDays, most); err != nil {
			return nil, ruleErr(err)
		}
	}
	out := &ruleSeen{Matches: seen.Matches, Total: seen.Total, Unread: seen.Unread, PerDay: seen.PerDay, Days: previewDays, Asks: r.Asks(), Unseen: len(seen.Unseen)}
	sample := seen.Sample
	switch {
	case !out.Asks:
		sample = sample[:min(5, len(sample))]
	case !ask:
		sample = nil // which of them it takes is not known
	case len(sample) > 0:
		m, _, err := s.model(ctx, v)
		if err != nil {
			return nil, err
		}
		batch := make([]store.ToTag, len(sample))
		for i := range sample {
			it, err := s.Store.Item(ctx, sample[i].ID)
			if err != nil {
				return nil, err
			}
			batch[i] = store.ToTag{ID: it.ID, Title: it.Title, Content: it.Content}
			if it.Content == "" {
				batch[i].Content = html.EscapeString(it.Summary)
			}
		}
		took, err := s.about(ctx, m, r, batch)
		if err != nil {
			s.Log.Warn("ai", "err", err)
			return nil, errAI
		}
		out.Asked, out.Matches = len(sample), len(took)
		sample = slices.DeleteFunc(sample, func(it store.Item) bool { return !slices.Contains(took, it.ID) })
	}
	out.sample = sample
	out.Items = make([]itemView, len(sample))
	for i := range sample {
		out.Items[i] = itemOf(&sample[i])
	}
	return out, nil
}

const draftRuleSystem = `You turn a person's sentence into one rule of their feed reader. A rule has conditions ("when"), all of which an ` +
	`article must meet, and actions ("then"), all of which happen to it. Answer with a JSON object only, no other text:
{"when": [{"field": "title", "not": false, "values": ["…"]}], "then": [{"do": "read"}], "left": ""}

The conditions, by "field"; any one of its "values" is enough, and "not": true asks that none of them be there:
- "title", "text", "author", "any" (title, author and text together): words or short phrases to find. A word is also found inside longer ones; inside double quotes only as it is written, which short names and acronyms need ("\"AI\"").
- "about": exactly one value, a short description of what the article is about, in the person's language. An AI reads every article to judge it.
- "source": names from the list of sources. "folder": names from the list of folders.
- "kind": "article", "podcast" or "newsletter".
- "longer" or "shorter": no values, but "minutes": a number, to read or to listen to.
- "paid": no values; the article's own site says it is behind a paywall, for subscribers only. With "not": true, it does not say so.
Use words when the person says which words, or names a person, a product, a company or anything that is always called by its name. Use "about" when they describe a subject, a tone or a sort of article that no short list of words would find. Never use both for the same thing. At least one condition must not have "not".

The actions, by "do": "read" marks as read, also for hiding, skipping or not wanting; "keep" keeps for good in the memory; "label" puts in the collection named in "label", written as in the list of collections when it is there; "later" puts off, with "until": "tomorrow", "weekend" or "someday"; "queue" adds to what they will listen to. "read" and "later" cannot be together.

If the rule leaves out something the person asked for, because no condition or action does it, say what in "left", in a few words of their language; otherwise leave it empty. If the sentence is not a rule, answer {"when": [], "then": [], "left": ""}.`

// ruleDraft is a rule made from a sentence, not kept. Left is what the sentence asks for and the rule does not do.
type ruleDraft struct {
	Rule store.Rule `json:"rule"`
	Left string     `json:"left,omitempty"`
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
		return errSentence
	}
	draft, err := s.ruleOf(r.Context(), v, in.Text)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, draft)
	return nil
}

// ruleOf has the AI turn a sentence into a rule.
func (s *Server) ruleOf(ctx context.Context, v *visitor, sentence string) (*ruleDraft, error) {
	subs, err := s.Store.Subscriptions(ctx, s.Now())
	if err != nil {
		return nil, err
	}
	labels, err := s.Store.Labels(ctx)
	if err != nil {
		return nil, err
	}
	m, _, err := s.model(ctx, v)
	if err != nil {
		return nil, err
	}
	sources, folders, collections := map[string]string{}, map[string]string{}, map[string]string{}
	var data strings.Builder
	list := func(tag, name string) {
		data.WriteString("<" + tag + ">" + html.EscapeString(name) + "</" + tag + ">\n")
	}
	for _, sub := range subs {
		if key := words.Fold(sub.Name); sources[key] == "" {
			sources[key] = sub.ID
			list("source", sub.Name)
		}
		if key := words.Fold(sub.Folder); sub.Folder != "" && folders[key] == "" {
			folders[key] = sub.Folder
			list("folder", sub.Folder)
		}
	}
	for _, l := range labels[:min(shelfMost, len(labels))] {
		collections[words.Fold(l.Label)] = l.Label
		list("collection", l.Label)
	}
	out, err := s.complete(ctx, m, ai.Prompt{System: draftRuleSystem, Data: data.String(), Ask: "Sentence: " + sentence, Quick: true, Task: ai.TaskRule})
	if err != nil {
		return nil, err
	}
	var got struct {
		When []store.Condition `json:"when"`
		Then []store.Action    `json:"then"`
		Left string            `json:"left"`
	}
	start, end := strings.Index(out, "{"), strings.LastIndex(out, "}")
	if start < 0 || end < start || json.Unmarshal([]byte(out[start:end+1]), &got) != nil {
		return nil, errNoRule
	}
	draft := &ruleDraft{Rule: store.Rule{Then: got.Then}, Left: strings.Join(strings.Fields(got.Left), " ")}
	// What the model names is found as the person wrote it. What is not there is said, never guessed.
	for _, c := range got.When {
		known := map[string]map[string]string{"source": sources, "folder": folders}[c.Field]
		if known != nil {
			names := c.Values
			c.Values = nil
			for _, name := range names {
				if is := known[words.Fold(strings.TrimSpace(html.UnescapeString(name)))]; is != "" {
					c.Values = append(c.Values, is)
				} else {
					draft.Left = strings.TrimPrefix(draft.Left+", “"+name+"”", ", ")
				}
			}
			if len(c.Values) == 0 {
				continue
			}
		}
		draft.Rule.When = append(draft.Rule.When, c)
	}
	for i, a := range draft.Rule.Then {
		if a.Do == "label" {
			name := strings.TrimSpace(html.UnescapeString(a.Label))
			draft.Rule.Then[i].Label = name
			if is, ok := collections[words.Fold(name)]; ok {
				draft.Rule.Then[i].Label = is
			}
		}
	}
	if len(draft.Rule.When) == 0 || len(draft.Rule.Then) == 0 || draft.Rule.Check() != nil {
		return nil, errNoRule
	}
	if left := []rune(draft.Left); len(left) > 300 {
		draft.Left = string(left[:300])
	}
	return draft, nil
}
