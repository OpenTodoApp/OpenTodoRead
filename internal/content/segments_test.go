package content

import (
	"slices"
	"testing"
)

func TestSegments(t *testing.T) {
	safe := `<h2>The tide</h2><p>Boats <a href="https://a.example/" rel="nofollow">leave</a> <em>early</em>.<img src="/api/v1/image?u=x"/></p>` +
		`<ul><li>One<ul><li>Two</li></ul></li></ul><pre><code>go run</code></pre><p>12:30</p><figure><img src="/y"/><figcaption>Quay</figcaption></figure>`
	s := Split(safe)
	want := []string{"The tide", `Boats <a n="1">leave</a> <em>early</em>.<img n="2"/>`, "One", "Two", "Quay"}
	if !slices.Equal(s.Texts, want) {
		t.Fatalf("%q", s.Texts)
	}
	got := s.Join(map[int]string{
		0: "La marea",
		// The link keeps its address whatever comes back with it, and what was not there does not come in.
		1: `Le barche <em onclick="x()">presto</em> <a n="1" href="https://evil.example/">partono</a> <a href="https://evil.example/">qui</a><img src="https://evil.example/p.png"><script>alert(1)</script><p>.</p>`,
		3: "Due",
	})
	if got != `<h2>La marea</h2><p>Le barche <em>presto</em> <a href="https://a.example/" rel="nofollow">partono</a> qui.<img src="/api/v1/image?u=x"/></p>`+
		`<ul><li>One<ul><li>Due</li></ul></li></ul><pre><code>go run</code></pre><p>12:30</p><figure><img src="/y"/><figcaption>Quay</figcaption></figure>` {
		t.Errorf("%s", got)
	}
	// Nor is a place that links go to lost for having been forgotten.
	if got := Split(`<p><a id="in-1"></a>The tide</p>`).Join(map[int]string{0: "La marea"}); got != `<p>La marea<a id="in-1"></a></p>` {
		t.Errorf("%s", got)
	}
	if s := Split(""); len(s.Texts) != 0 || s.Join(nil) != "" {
		t.Error("nothing is nothing")
	}
}
