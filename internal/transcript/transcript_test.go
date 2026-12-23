package transcript

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// What two people say, in every kind of file a podcast publishes: read the same from all of them.
func TestEveryKindOfFileSaysTheSame(t *testing.T) {
	timed := `<p data-at="0" data-clock="0:00"><strong>Ada:</strong> Is it on? It is &lt;on&gt;.</p>
<p data-at="4" data-clock="0:04"><strong>Bo:</strong> Then &amp; there.</p>
<p data-at="3723" data-clock="1:02:03"><strong>Ada:</strong> Bye.</p>`
	untimed := `<p><strong>Ada:</strong> Is it on? It is &lt;on&gt;.</p>
<p><strong>Bo:</strong> Then &amp; there.</p>
<p><strong>Ada:</strong> Bye.</p>`
	for name, c := range map[string]struct{ body, want string }{
		"vtt": {"\ufeffWEBVTT\r\n\r\nNOTE made by\r\na machine\r\n\r\n1\r\n00:00.500 --> 00:02.000 align:start\r\n<v.loud Ada>Is it <i>on</i>?</v>\r\n\r\n" +
			"00:02.000 --> 00:04.000\r\nIt is\r\n&lt;on&gt;.\r\n\r\n00:04.000 --> 00:05.000\r\n<v Bo>Then &amp; there.\r\n\r\n01:02:03.000 --> 01:02:04.000\r\n<v Ada>Bye.\r\n\r\n01:02:04.000 --> 01:02:05.000\r\n<v Ada>Bye.", timed},
		"srt": {"1\n00:00:00,500 --> 00:00:02,000\nAda: Is it on?\n\n2\n00:00:02,000 --> 00:00:04,000\nIt is\n&lt;on&gt;.\n\n\n3\n00:00:04,000 --> 00:00:05,000\nBo: Then &amp; there.\n\n4\n" +
			"01:02:03,000 --> 01:02:04,000\nAda: Bye.", timed},
		"json": {`{"version":"1.0.0","segments":[{"speaker":"Ada","startTime":0.5,"body":"Is it on?"},{"speaker":"Ada","startTime":"2.0","body":"It is <on>."},` +
			`{"speaker":"Bo","startTime":4,"body":"Then & there."},{"speaker":"Ada","startTime":3723.9,"body":"Bye."}]}`, timed},
		"html": {`<html><head><title>No</title></head><body><nav><p>Menu</p></nav><cite>Ada:</cite><time>0:00</time><p>Is it <b>on</b>? It is &lt;on&gt;.</p><cite>Bo:</cite><time>0:04</time>` +
			`<p>Then &amp; there.</p><cite>Ada</cite><time>1:02:03</time><p>Bye.</p><script>alert(1)</script></body></html>`, timed},
		"html without times": {`<cite>Ada:</cite><p>Is it on? It is &lt;on&gt;.</p><cite>Bo:</cite><p>Then &amp; there.</p><cite>Ada:</cite><p>Bye.</p>`, untimed},
		"text":               {"Ada: Is it on? It is <on>.\n\nBo: Then & there.\n \nAda: Bye.\n", untimed},
	} {
		lines, err := Read([]byte(c.body), "")
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if got := HTML(Paragraphs(lines)); got != c.want {
			t.Errorf("%s:\n%s\nwant\n%s", name, got, c.want)
		}
	}
}

func TestNothingSaid(t *testing.T) {
	for _, body := range []string{"", "WEBVTT\n\n", `{"segments":[]}`, `{"segments":[{"body":" "}]}`, "<html><body><div>Sign in</div></body></html>"} {
		if _, err := Read([]byte(body), ""); !errors.Is(err, ErrNone) {
			t.Errorf("%q: %v", body, err)
		}
	}
	if _, err := Read([]byte(`{"segments":`), ""); err == nil {
		t.Error("half a file was read")
	}
}

// What only looks like a name stays in the sentence.
func TestNotAName(t *testing.T) {
	lines, err := Read([]byte("One thing: it rains.\n\nMilan: it rains there too."), "")
	if err != nil || lines[0].Speaker != "" || lines[1].Speaker != "" {
		t.Fatalf("%v %+v", err, lines)
	}
}

// A file in an old character set, as its host says.
func TestCharset(t *testing.T) {
	lines, err := Read([]byte("Perch\xe9 no."), "text/plain; charset=iso-8859-1")
	if err != nil || lines[0].Text != "Perché no." {
		t.Fatalf("%v %v", lines, err)
	}
}

// One who speaks for an hour is read in paragraphs that end with a sentence, and without full stops all the same.
func TestLongSpeech(t *testing.T) {
	var talk, mumble []Line
	for i := range 200 {
		talk = append(talk, Line{At: i * 3, Speaker: "Ada", Text: fmt.Sprintf("This is what I say at number %d.", i)})
		mumble = append(mumble, Line{At: i * 3, Text: "and then and then and then"})
	}
	for _, lines := range [][]Line{talk, mumble} {
		ps := Paragraphs(lines)
		if len(ps) < 5 || len(ps) > 25 {
			t.Fatalf("%d paragraphs", len(ps))
		}
		for i, p := range ps {
			if len(p.Text) > paragraphMost || (i > 0 && (p.Speaker != "" || p.At <= ps[i-1].At)) {
				t.Errorf("paragraph %d: %+v", i, p)
			}
			if lines[0].Speaker != "" && !strings.HasSuffix(p.Text, ".") {
				t.Errorf("cut in a sentence: %q", p.Text)
			}
		}
	}
}

func TestSeconds(t *testing.T) {
	for s, want := range map[string]int{"0:14": 14, "01:02:03.400": 3723, "00:00:01,920": 1, "[1:05]": 65, "63": 63, "": -1, "soon": -1,
		"1:2:3:4": -1, "-3": -1, "NaN": -1, "1e99": -1} {
		if got := Seconds(s); got != want {
			t.Errorf("%q: %d, want %d", s, got, want)
		}
	}
}
