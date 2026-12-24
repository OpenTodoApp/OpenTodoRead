package content

import (
	"net/url"
	"regexp"
	"strings"
)

var videoID = regexp.MustCompile(`^[\w-]{11}$`)

// VideoID is which YouTube video an address is the page of, however it is written; empty for any other address.
func VideoID(address string) string {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" && u.Scheme != "http" {
		return ""
	}
	id, path := "", strings.Trim(u.Path, "/")
	switch strings.ToLower(u.Hostname()) {
	case "youtu.be":
		id = path
	case "youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com":
		if kind, rest, _ := strings.Cut(path, "/"); path == "watch" {
			id = u.Query().Get("v")
		} else if kind == "shorts" || kind == "live" || kind == "embed" {
			id = rest
		}
	}
	if !videoID.MatchString(id) {
		return ""
	}
	return id
}

// VideoAddress is where the page of a YouTube video is, and VideoShort where that of a short one may be: their feeds
// name one or the other.
func VideoAddress(id string) string { return "https://www.youtube.com/watch?v=" + id }

// VideoShort is the other address, of a short video.
func VideoShort(id string) string { return "https://www.youtube.com/shorts/" + id }

// VideoPlayer is YouTube's own player of a video, the one that keeps nothing in the browser before it plays.
func VideoPlayer(id string) string { return "https://www.youtube-nocookie.com/embed/" + id }

// VideoPicture is the still picture of a video.
func VideoPicture(id string) string { return "https://i.ytimg.com/vi/" + id + "/hqdefault.jpg" }
