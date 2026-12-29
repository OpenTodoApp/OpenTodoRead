package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode"
)

// Demo is the provider of the public demo: a model that is not one. It answers from the articles it is given, with
// their own sentences, reaches nothing and costs nothing, and says that it is a demo.
const Demo = "demo"

type demo struct{}

var (
	demoArticle    = regexp.MustCompile(`(?s)<article([^>]*)>\s*<title>(.*?)</title>\s*(.*?)</article>`)
	demoN          = regexp.MustCompile(`n="(\d+)"`)
	demoCollection = regexp.MustCompile(`<collection name="([^"]*)">`)
	demoSentence   = regexp.MustCompile(`[^.!?]+[.!?]+`)
)

type demoPiece struct {
	n           int
	title, text string
}

func demoPieces(data string) []demoPiece {
	var all []demoPiece
	for i, m := range demoArticle.FindAllStringSubmatch(data, -1) {
		p := demoPiece{n: i + 1, title: html.UnescapeString(m[2]), text: html.UnescapeString(strings.TrimSpace(m[3]))}
		if n := demoN.FindStringSubmatch(m[1]); n != nil {
			_, _ = fmt.Sscan(n[1], &p.n)
		}
		all = append(all, p)
	}
	return all
}

// sentences are the first few sentences of a text, or its start when it has none.
func sentences(text string, most int) []string {
	var out []string
	for _, s := range demoSentence.FindAllString(text, -1) {
		if s = strings.TrimSpace(s); len([]rune(s)) >= 20 {
			out = append(out, s)
		}
		if len(out) == most {
			break
		}
	}
	if len(out) == 0 && strings.TrimSpace(text) != "" {
		r := []rune(strings.TrimSpace(text))
		out = append(out, string(r[:min(len(r), 160)]))
	}
	return out
}

func (demo) ask(_ context.Context, p Prompt) (string, Tokens, error) {
	it := strings.Contains(p.System, "Italian")
	pieces := demoPieces(p.Data)
	switch p.Task {
	case TaskAsk:
		var b strings.Builder
		if it {
			b.WriteString("Questa è la demo: l'AI è finta, e risponde con frasi degli articoli che ha trovato.\n\n")
		} else {
			b.WriteString("This is the demo: the AI is pretend, and answers with sentences of the articles it found.\n\n")
		}
		for _, a := range pieces[:min(3, len(pieces))] {
			if s := sentences(a.text, 1); len(s) > 0 {
				fmt.Fprintf(&b, "%s [%d]\n", s[0], a.n)
			}
		}
		return strings.TrimSpace(b.String()), Tokens{}, nil
	case TaskSummary:
		if len(pieces) == 0 {
			return "", Tokens{}, nil
		}
		lines := []string{map[bool]string{true: "**Demo:** le prime frasi dell'articolo, senza modello.", false: "**Demo:** the article's first sentences, without a model."}[it], ""}
		for _, s := range sentences(pieces[0].text, 3) {
			lines = append(lines, "- "+s)
		}
		return strings.Join(lines, "\n"), Tokens{}, nil
	case TaskPassage:
		if it {
			return "(Demo) L'AI è finta: qui il tuo modello spiegherebbe, tradurrebbe o risponderebbe su queste parole.", Tokens{}, nil
		}
		return "(Demo) The AI is pretend: here your model would explain, translate or answer about these words.", Tokens{}, nil
	case TaskTranslate:
		return p.Data, Tokens{}, nil // the text as it is: a pretend model speaks no language
	case TaskRule:
		return demoRule(strings.TrimPrefix(p.Ask, "Sentence: ")), Tokens{}, nil
	case TaskAbout:
		// The demo takes the articles whose title or text has one of the long words of what the rule says.
		fit := []int{}
		for _, a := range pieces {
			for _, w := range frequent(p.Ask[strings.Index(p.Ask, "\n")+1:], 20) {
				if strings.Contains(strings.ToLower(a.title+" "+a.text), w) {
					fit = append(fit, a.n)
					break
				}
			}
		}
		raw, err := json.Marshal(fit)
		return string(raw), Tokens{}, err
	case TaskPick:
		why := map[bool]string{true: "(Demo) Scelto senza modello, tra i primi", false: "(Demo) Chosen without a model, among the first"}[it]
		var out []map[string]any
		for _, a := range pieces[:min(5, len(pieces))] {
			out = append(out, map[string]any{"n": a.n, "why": why})
		}
		raw, err := json.Marshal(out)
		return string(raw), Tokens{}, err
	case TaskDraftPrompt:
		now := strings.TrimPrefix(p.Ask, "Their prompt now: ")
		if it {
			return strings.TrimSpace(now + " (Demo) Più articoli come quelli che hai voluto, meno come quelli che hai scartato."), Tokens{}, nil
		}
		return strings.TrimSpace(now + " (Demo) More like the ones you wanted, fewer like the ones you refused."), Tokens{}, nil
	case TaskPlace:
		// The demo files a kept article under the most frequent word of its title.
		title := p.Data
		if a, b := strings.Index(title, "<title>"), strings.Index(title, "</title>"); a >= 0 && b > a {
			title = title[a+len("<title>") : b]
		}
		category := "Demo"
		if w := frequent(title, 1); len(w) > 0 {
			r := []rune(w[0])
			category += "/" + strings.ToUpper(string(r[:1])) + string(r[1:])
		}
		raw, err := json.Marshal(map[string]string{"category": category})
		return string(raw), Tokens{}, err
	case TaskCollect:
		// The demo puts an article in a collection its title names, and makes one of the word several titles share.
		names := demoCollection.FindAllStringSubmatch(p.Data, -1)
		shared := map[string]int{}
		for _, a := range pieces {
			for _, w := range frequent(a.title, 20) {
				shared[w]++
			}
		}
		var out []map[string]any
		for _, a := range pieces {
			in, fresh := []string{}, ""
			for _, m := range names {
				if name := html.UnescapeString(m[1]); strings.Contains(strings.ToLower(a.title), strings.ToLower(name)) {
					in = append(in, name)
				}
			}
			for _, w := range frequent(a.title, 20) {
				if shared[w] > 1 && shared[w] > shared[strings.ToLower(fresh)] {
					r := []rune(w)
					fresh = strings.ToUpper(string(r[:1])) + string(r[1:])
				}
			}
			out = append(out, map[string]any{"n": a.n, "collections": in, "new": fresh})
		}
		raw, err := json.Marshal(out)
		return string(raw), Tokens{}, err
	case TaskTag:
		var out []map[string]any
		for _, a := range pieces {
			out = append(out, map[string]any{"n": a.n, "topics": frequent(a.title+" "+a.title+" "+a.text, 2)})
		}
		raw, err := json.Marshal(out)
		return string(raw), Tokens{}, err
	}
	return "OK", Tokens{}, nil
}

// demoRule reads a sentence the way a person types it to the demo: the last long word is what to look for.
func demoRule(sentence string) string {
	low := strings.ToLower(sentence)
	action := map[string]string{"do": "read"}
	has := func(any ...string) bool {
		return slices.ContainsFunc(any, func(w string) bool { return strings.Contains(low, w) })
	}
	switch {
	case has("conserva", "salva", "keep", "save", "збереж", "сохран"):
		action["do"] = "keep"
	case has("raccolta", "collection", "etichett", "label", "колекц", "коллекц"):
		action["do"] = "label"
	case has("weekend"):
		action["do"], action["until"] = "later", "weekend"
	case has("più tardi", "rimanda", "later", "put off", "пізніше", "позже"):
		action["do"], action["until"] = "later", "someday"
	}
	var word string
	for _, w := range strings.FieldsFunc(low, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if len([]rune(w)) >= 4 && !demoStop[w] {
			word = w
		}
	}
	if word == "" {
		return `{"when": [], "then": []}`
	}
	if action["do"] == "label" {
		r := []rune(word)
		action["label"] = strings.ToUpper(string(r[:1])) + string(r[1:])
	}
	when := []map[string]any{{"field": "any", "values": []string{word}}}
	if has("podcast", "подкаст") {
		when = append(when, map[string]any{"field": "kind", "values": []string{"podcast"}})
	}
	raw, _ := json.Marshal(map[string]any{"when": when, "then": []any{action}, "left": ""})
	return string(raw)
}

// frequent are the words a text uses most, long ones only, as topics.
func frequent(text string, most int) []string {
	count := map[string]int{}
	for _, w := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) }) {
		if len([]rune(w)) >= 6 && !demoStop[w] {
			count[w]++
		}
	}
	words := make([]string, 0, len(count))
	for w := range count {
		words = append(words, w)
	}
	sort.Slice(words, func(i, j int) bool {
		if count[words[i]] != count[words[j]] {
			return count[words[i]] > count[words[j]]
		}
		return words[i] < words[j]
	})
	return words[:min(most, len(words))]
}

var demoStop = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`segna letti letto lette leggi salva salvali etichetta parlano parla tutti
		quelli quello quella sono degli delle della dello mark read save label everything about that with from which their there
		these those would could should articles article articoli articolo where while other after before through between
		because people really about weekend podcast raccolta collection metti mettili conserva rimanda rimandali tardi parlano this true article fits another always without within`) {
		demoStop[w] = true
	}
}
