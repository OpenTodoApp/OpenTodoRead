package social

import (
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/feed"
)

func parse(t *testing.T, s string) *url.URL {
	t.Helper()
	u, err := url.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func bsky(id, reply, at, text, more string) string {
	author := `"author":{"did":"did:plc:ada","handle":"ada.example","displayName":"Ada"}`
	in := ""
	if reply != "" {
		in = `,"reply":{"parent":{"uri":"at://did:plc:ada/app.bsky.feed.post/` + reply + `",` + author + `,"record":{"text":"before","createdAt":"2026-01-01T00:00:00Z"}}}`
	}
	return `{"post":{"uri":"at://did:plc:ada/app.bsky.feed.post/` + id + `",` + author + `,"record":{"text":"` + text + `","createdAt":"` + at + `"` + more + `}` + in + `}`
}

func contains(t *testing.T, it feed.Item, all ...string) {
	t.Helper()
	for _, want := range all {
		if !strings.Contains(it.Content, want) {
			t.Errorf("%q is not in %s", want, it.Content)
		}
	}
}

func TestBlueskyThreads(t *testing.T) {
	answer := `{"feed":[` + strings.Join([]string{
		bsky("lost", "older", "2026-01-05T10:00:00Z", "end of a thread that began before", "}"),
		bsky("late", "c", "2026-01-04T10:00:00Z", "news", "}"),
		bsky("c", "b", "2026-01-01T10:02:00Z", "third", "}"),
		bsky("b", "a", "2026-01-01T10:01:00Z", "second", "}"),
		bsky("a", "", "2026-01-01T10:00:00Z", `first & è link\n\nmore\nlines`, `,"facets":[{"index":{"byteStart":11,"byteEnd":15},"features":[{"uri":"https://a.example/?x=1&y=2"}]}]},"embed":{"images":[{"fullsize":"https://a.example/i.jpg","alt":"A \"cat\""}]}`),
		strings.TrimSuffix(bsky("r", "", "2026-01-01T09:00:00Z", "somebody's", "}"), "}") + `,"reason":{"$type":"app.bsky.feed.defs#reasonRepost"}}`,
	}, ",") + `]}`
	items, err := BlueskyItems([]byte(answer), true)
	if err != nil || len(items) != 2 {
		t.Fatal(err, items)
	}
	late, first := items[0], items[1]
	if first.GUID != "at://did:plc:ada/app.bsky.feed.post/a" || first.URL != "https://bsky.app/profile/ada.example/post/a" || first.Title != "first & è link more lines" || first.Author != "" {
		t.Errorf("%+v", first)
	}
	contains(t, first, `<p>first &amp; è <a href="https://a.example/?x=1&amp;y=2">link</a></p><p>more<br>lines</p><figure><img src="https://a.example/i.jpg" alt="A &#34;cat&#34;"></figure><p>second</p><p>third</p>`)
	contains(t, late, "<blockquote><p><a href=\"https://bsky.app/profile/ada.example/post/c\">Ada (@ada.example)</a></p><p>third</p></blockquote><p>news</p>")
	if _, err := BlueskyItems([]byte(`{"error":"no"}`), true); err == nil {
		t.Error("an error read as posts")
	}
}

func TestBlueskyQuotesAndWarnings(t *testing.T) {
	quoted := `{"uri":"at://did:plc:bob/app.bsky.feed.post/q","author":{"handle":"bob.example"},"value":{"text":"<b>said</b>"},"embeds":[{"playlist":"https://v.example/p.m3u8","thumbnail":"https://v.example/t.jpg"}]}`
	answer := `{"feed":[` + strings.Join([]string{
		bsky("both", "", "2026-01-01T10:00:00Z", "look", `},"embed":{"media":{"external":{"uri":"https://a.example/","title":"A page","description":"of it"}},"record":{"record":`+quoted+`}}`),
		bsky("one", "", "2026-01-01T09:00:00Z", "", `},"labels":[{"val":"porn"}],"embed":{"images":[{"fullsize":"https://a.example/i.jpg","alt":"seen"}]}`),
		bsky("gone", "", "2026-01-01T08:00:00Z", "it was", `},"embed":{"record":{"uri":"at://did:plc:bob/app.bsky.feed.post/g","notFound":true}}`),
	}, ",") + `]}`
	items, err := BlueskyItems([]byte(answer), false)
	if err != nil || len(items) != 3 {
		t.Fatal(err, items)
	}
	contains(t, items[0], "<p>look</p>", "A page</a><br>of it", "@bob.example</a></p><p>&lt;b&gt;said&lt;/b&gt;</p>", "https://v.example/t.jpg")
	if items[0].Author != "Ada (@ada.example)" {
		t.Error(items[0].Author)
	}
	contains(t, items[1], "<details><summary>Adult content</summary>")
	if items[1].Title != "Adult content" {
		t.Error("the title says what the warning hides:", items[1].Title)
	}
	if items[2].Content != "<p>it was</p>" {
		t.Error(items[2].Content)
	}
}

func TestMastodon(t *testing.T) {
	answer := `[
	 {"id":"4","url":"https://m.example/@ada/4","created_at":"2026-01-02T09:00:00Z","spoiler_text":"Film ending","content":"<p>They win</p>","account":{"acct":"ada"}},
	 {"id":"3","url":"https://m.example/@ada/3","in_reply_to_id":"9","created_at":"2026-01-01T12:00:00Z","content":"<p>lost</p>","account":{"acct":"ada"}},
	 {"id":"2","url":"https://m.example/@ada/2","in_reply_to_id":"1","created_at":"2026-01-01T10:01:00Z","content":"<p>second</p>","account":{"acct":"ada"},"poll":{"options":[{"title":"Yes"},{"title":"No"}]}},
	 {"id":"1","url":"https://m.example/@ada/1","created_at":"2026-01-01T10:00:00Z","content":"<p class=\"quote-inline\">RE: x</p><p>first <a href=\"https://m.example/tags/x\">#<span>x</span></a></p>","account":{"acct":"ada"},
	  "media_attachments":[{"type":"image","url":"https://m.example/i.jpg","description":"A cat"}],
	  "quote":{"state":"accepted","quoted_status":{"id":"7","url":"https://o.example/@bob/7","content":"<p>quoted</p>","account":{"acct":"bob@o.example","display_name":"Bob"}}}}]`
	items, err := MastodonItems([]byte(answer))
	if err != nil || len(items) != 2 {
		t.Fatal(err, items)
	}
	if items[0].Title != "Film ending" {
		t.Error(items[0].Title)
	}
	contains(t, items[0], "<details><summary>Film ending</summary><p>They win</p></details>")
	if items[1].Title != "first #x" || items[1].GUID != "https://m.example/@ada/1" {
		t.Errorf("%+v", items[1])
	}
	contains(t, items[1], `alt="A cat"`, "Bob (@bob@o.example)</a></p><p>quoted</p></blockquote><p>second</p><ul><li>Yes</li><li>No</li></ul>")
	if strings.Contains(items[1].Content, "RE:") {
		t.Error("the quoted post's address stands beside it")
	}
	u := parse(t, "https://m.example/@ada.rss")
	if Network(u) != "Mastodon" || MastodonWho(u) != "https://m.example/api/v1/accounts/lookup?acct=ada" || MastodonNumber([]byte(`{"id":"../x"}`)) != "" {
		t.Error("the account is asked for elsewhere")
	}
	for _, other := range []string{"https://m.example/feed.rss", "https://m.example/@ada/rss", "https://bsky.app/profile/ada.example"} {
		if n := Network(parse(t, other)); n != "" {
			t.Errorf("%s is of %s", other, n)
		}
	}
}

func TestPeople(t *testing.T) {
	people, left, err := MastodonPeople([]byte(`[{"acct":"bob","username":"bob","url":"https://m.example/@bob"},{"acct":"eve@pixelfed.example","username":"eve","display_name":"Eve","url":"https://pixelfed.example/eve"},{"acct":"x@threads.example","url":"https://threads.example/@x/"}]`))
	if err != nil || left != 1 || len(people) != 2 || people[0].Feed != "https://m.example/@bob.rss" || people[0].Handle != "@bob@m.example" || people[1].Feed != "https://pixelfed.example/users/eve.atom" {
		t.Error(people, left, err)
	}
	people, after, err := BlueskyPeople([]byte(`{"follows":[{"did":"did:plc:b","handle":"bob.example"}],"cursor":"n"}`))
	if err != nil || after != "n" || len(people) != 1 || people[0].Feed != "https://bsky.app/profile/did:plc:b/rss" {
		t.Error(people, after, err)
	}
	for file, want := range map[string]string{
		"Account address,Show boosts,Notify on new posts,Languages\nada@m.example,true,false,\n":                                         "Mastodon https://m.example/@ada.rss",
		"\xef\xbb\xbfID canale,URL canale,Titolo canale\nUCabcdefghijklmnopqrstuv,http://www.youtube.com/channel/x,\"Quay, the show\"\n": "YouTube https://www.youtube.com/feeds/videos.xml?channel_id=UCabcdefghijklmnopqrstuv",
		"hello,world\n1,2\n": " ",
	} {
		network, people := List([]byte(file))
		got := network + " "
		for _, p := range people {
			got += p.Feed
		}
		if got != want {
			t.Errorf("%q is %q, not %q", file, got, want)
		}
	}
}

// Every post of an answer may reply to the same long one.
func TestManyRepliesToALongPost(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	long := strings.Repeat("long ", 40000)
	for _, before := range []post{
		{id: "0", name: "Ada", handle: "ada", text: long, words: "<p>" + long + "</p>"},
		{id: "0", name: "Ada", handle: "ada", text: "x", words: "<p>x</p>", warning: long},
		{id: "0", name: long, handle: "ada", text: "x", words: "<p>x</p>"},
	} {
		posts := []post{before}
		for i := range 50_000 {
			posts = append(posts, post{id: "r" + strconv.Itoa(i), parent: "0", handle: "bob", text: "yes", words: "<p>yes</p>", at: now})
		}
		size := 0
		all := items(posts, false)
		if len(all) != mostPosts {
			t.Fatalf("%d articles", len(all))
		}
		for _, it := range all {
			size += len(it.Content)
			if it.GUID != "0" && !strings.HasSuffix(it.Content, "<p>yes</p>") {
				t.Fatalf("a reply lost its words: %.100s", it.Content)
			}
		}
		if size > 2*len(long) {
			t.Errorf("%d bytes became %d", len(long), size)
		}
	}
}
