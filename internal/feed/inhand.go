package feed

import (
	"encoding/json"
	"net/url"
	"regexp"
	"strings"
)

// InHand is the address a person means by what they copied: without the scheme with which a site opens a reader, out of
// the link of another reader or of a search engine, and in full when written short (r/name). Anything else comes back as it is.
func InHand(written string) string {
	s := strings.Trim(strings.TrimSpace(written), "<>\"'“”«»")
	if m := readerScheme.FindString(s); m != "" {
		if s = s[len(m):]; !strings.Contains(s, "://") {
			s = "https://" + strings.TrimLeft(s, "/")
		}
	}
	if m := community.FindStringSubmatch(s); m != nil {
		return "https://www.reddit.com/" + strings.ToLower(m[1]) + "/" + m[2]
	}
	for range 3 { // a link in a link, as a search engine's to a reader's
		inner := inside(s)
		if inner == "" {
			break
		}
		s = inner
	}
	if m := telegram.FindStringSubmatch(s); m != nil {
		return "https://t.me/s/" + m[1] // the channel as a page, which the other address only invites to
	}
	return s
}

var (
	readerScheme = regexp.MustCompile(`(?i)^(feed|rss|podcast|pcast|itpc|view-source):(//)?`)
	community    = regexp.MustCompile(`(?i)^/?(r|u)/([\w-]{2,40})/?$`)
	telegram     = regexp.MustCompile(`(?i)^(?:https?://)?(?:t|telegram)\.me/([a-z]\w{4,31})/?(?:\d+/?)?$`)
	// inReader is a feed in the path of a reader's page: /i/subscription/feed/https://… at Feedly, /feed/https://… at Inoreader.
	inReader = regexp.MustCompile(`(?i)/feed/(https?:/.+)$`)
)

// inside is the address that a link of another service carries; empty when it carries none.
func inside(address string) string {
	u, err := url.Parse(address)
	if err != nil {
		return ""
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	got := ""
	switch host {
	case "feedly.com", "inoreader.com", "theoldreader.com", "newsblur.com", "feedbin.com", "reader.miniflux.app":
		if m := inReader.FindStringSubmatch(u.Path); m != nil {
			if got = m[1]; u.RawQuery != "" && !strings.Contains(strings.ToLower(u.EscapedPath()), "%3f") {
				got += "?" + u.RawQuery
			}
			got = oneSlash.ReplaceAllString(got, "$1://")
			break
		}
		for _, name := range []string{"url", "subscribe", "add_feed", "feed"} {
			if got = u.Query().Get(name); got != "" {
				break
			}
		}
	case "google.com":
		if u.Path == "/url" {
			if got = u.Query().Get("q"); got == "" {
				got = u.Query().Get("url")
			}
		}
	case "l.facebook.com", "l.instagram.com", "lm.facebook.com":
		got = u.Query().Get("u")
	case "duckduckgo.com":
		got = u.Query().Get("uddg")
	}
	if in, err := url.Parse(got); err != nil || in.Scheme != "http" && in.Scheme != "https" || in.Hostname() == "" {
		return ""
	}
	return got
}

// oneSlash mends https:/example.com, as some servers leave an address in a path.
var oneSlash = regexp.MustCompile(`(?i)^(https?):/+`)

// Closed is the name of the network that the page at u is on, when that network gives other apps no feed; empty for
// any other address. Asking it would bring a sign-in page, and the links at its foot.
func Closed(u *url.URL) string {
	host := strings.ToLower(u.Hostname())
	for _, sub := range []string{"www.", "m.", "mobile.", "open.", "web."} {
		host = strings.TrimPrefix(host, sub)
	}
	if name := closed[host]; name != "" {
		return name
	}
	if at := strings.IndexByte(host, '.'); at > 0 && closed[host[at+1:]] == "LinkedIn" { // it.linkedin.com
		return "LinkedIn"
	}
	return ""
}

var closed = map[string]string{"x.com": "X", "twitter.com": "X", "instagram.com": "Instagram", "facebook.com": "Facebook", "fb.com": "Facebook",
	"tiktok.com": "TikTok", "linkedin.com": "LinkedIn", "threads.net": "Threads", "threads.com": "Threads", "spotify.com": "Spotify",
	"twitch.tv": "Twitch", "patreon.com": "Patreon"}

// Embed is where a platform tells whose the video at u is (oEmbed); empty for other addresses. Author reads the answer.
func Embed(u *url.URL) string {
	host := strings.TrimPrefix(strings.TrimPrefix(strings.ToLower(u.Hostname()), "www."), "m.")
	var at string
	switch {
	case host == "youtu.be" && youtubeID.MatchString(strings.Trim(u.Path, "/")):
		at = "https://www.youtube.com/watch?v=" + strings.Trim(u.Path, "/")
	case host == "youtube.com" || host == "music.youtube.com":
		if id := u.Query().Get("v"); u.Path == "/watch" && youtubeID.MatchString(id) {
			at = "https://www.youtube.com/watch?v=" + id
		} else if m := youtubePath.FindStringSubmatch(u.Path); m != nil {
			at = "https://www.youtube.com/watch?v=" + m[1]
		}
	case host == "vimeo.com":
		if m := vimeoPath.FindStringSubmatch(u.Path); m != nil {
			return "https://vimeo.com/api/oembed.json?url=" + url.QueryEscape("https://vimeo.com/"+m[1])
		}
	}
	if at == "" {
		return ""
	}
	return "https://www.youtube.com/oembed?format=json&url=" + url.QueryEscape(at)
}

var (
	youtubeID   = regexp.MustCompile(`^[\w-]{11}$`)
	youtubePath = regexp.MustCompile(`^/(?:shorts|live|embed|v)/([\w-]{11})/?$`)
	vimeoPath   = regexp.MustCompile(`^/(\d{5,12})(?:/|$)`)
)

// Author is the page of who made a video, in an oEmbed answer.
func Author(answer []byte) string {
	var a struct {
		URL string `json:"author_url"`
	}
	if json.Unmarshal(answer, &a) != nil || !strings.HasPrefix(a.URL, "https://") {
		return ""
	}
	return a.URL
}
