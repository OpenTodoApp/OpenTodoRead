package social

import (
	"bytes"
	"encoding/csv"
	"net/url"
	"regexp"
	"strings"
)

var (
	address = regexp.MustCompile(`^@?([\w.-]{1,64})@((?:[A-Za-z0-9-]{1,63}\.)+[A-Za-z][A-Za-z0-9-]{1,62})$`)
	channel = regexp.MustCompile(`^UC[\w-]{22}$`)
)

// List reads the file in which a network hands over whom a person follows: Mastodon's following_accounts.csv, and
// YouTube's subscriptions.csv. Their first line is in the person's language, so the accounts are known by their shape.
// It is empty for another file.
func List(body []byte) (network string, people []Person) {
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(body, []byte("\xef\xbb\xbf"))))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	for {
		row, err := r.Read()
		if err != nil {
			break
		}
		first := strings.TrimSpace(row[0])
		if channel.MatchString(first) {
			name := first
			if len(row) > 2 && strings.TrimSpace(row[2]) != "" {
				name = strings.TrimSpace(row[2])
			}
			network = "YouTube"
			people = append(people, Person{Name: name, Handle: first, Feed: "https://www.youtube.com/feeds/videos.xml?channel_id=" + first,
				Page: "https://www.youtube.com/channel/" + first})
		} else if m := address.FindStringSubmatch(first); m != nil {
			page := &url.URL{Scheme: "https", Host: strings.ToLower(m[2]), Path: "/@" + m[1]}
			network = "Mastodon"
			people = append(people, Person{Name: "@" + m[1] + "@" + page.Host, Handle: "@" + m[1] + "@" + page.Host, Feed: page.String() + ".rss", Page: page.String()})
		}
	}
	return network, people
}
