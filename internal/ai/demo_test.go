package ai

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDemo(t *testing.T) {
	m, err := New(Config{Provider: Demo}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	data := `<article n="1" source="Go" date="2026-12-20">
<title>Go 1.26 is out</title>
The compiler is faster than ever before. Maps use less memory now. &lt;b&gt; is text.
</article>
<article n="2" source="Rust" date="2026-12-19">
<title>Rust 2027</title>
Rust plans a new edition for the compiler next year.
</article>`
	ask, _ := m.Complete(t.Context(), Prompt{System: "Answer in Italian.", Data: data, Ask: "Question: compiler?", Task: TaskAsk})
	if !strings.HasPrefix(ask, "Questa è la demo") || !strings.Contains(ask, "The compiler is faster than ever before. [1]") || !strings.Contains(ask, "[2]") {
		t.Errorf("ask %q", ask)
	}
	sum, _ := m.Complete(t.Context(), Prompt{System: "Write in English.", Data: data, Task: TaskSummary})
	if lines := strings.Split(sum, "\n"); len(lines) != 4 || !strings.Contains(lines[0], "Demo") || lines[3] != "- Maps use less memory now." {
		t.Errorf("summary %q", sum)
	}
	var rule struct {
		When []struct{ Values []string }
		Then []struct{ Do string }
	}
	out, _ := m.Complete(t.Context(), Prompt{Ask: "Sentence: segna letti gli articoli su crypto", Task: TaskRule})
	if json.Unmarshal([]byte(out), &rule) != nil || len(rule.When) != 1 || rule.When[0].Values[0] != "crypto" || len(rule.Then) != 1 || rule.Then[0].Do != "read" {
		t.Errorf("rule %q", out)
	}
	if out, _ = m.Complete(t.Context(), Prompt{Ask: "An article fits when all of this is true:\n- it is about this: \"a new compiler\"", Data: data, Task: TaskAbout}); out == "[]" {
		t.Errorf("about %q", out)
	}
	out, _ = m.Complete(t.Context(), Prompt{Data: data, Task: TaskTag})
	var tags []struct {
		N      int
		Topics []string
	}
	if json.Unmarshal([]byte(out), &tags) != nil || len(tags) != 2 || len(tags[0].Topics) == 0 || tags[0].Topics[0] != "compiler" && tags[1].Topics[0] != "compiler" {
		t.Errorf("tags %q", out)
	}
	out, _ = m.Complete(t.Context(), Prompt{Data: Collection{Name: "Rust"}.String() + strings.ReplaceAll(data, "Go 1.26 is out", "Compiler news") +
		Article{N: 3, Title: "The compiler, again"}.String(), Task: TaskCollect})
	var placed []struct {
		Collections []string
		New         string
	}
	if json.Unmarshal([]byte(out), &placed) != nil || len(placed) != 3 || placed[0].New != "Compiler" || placed[2].New != "Compiler" ||
		len(placed[1].Collections) != 1 || placed[1].Collections[0] != "Rust" || placed[1].New != "" {
		t.Errorf("collect %q", out)
	}
}
