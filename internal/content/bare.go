package content

import (
	"regexp"
	"strings"
)

// hnLines are what hnrss.org writes under every article of Hacker News in place of its text.
var hnLines = regexp.MustCompile(`(Article|Comments) URL: \S*|Points: \d+|# Comments: \d+`)

// Bare is text without the lines a feed writes the same under every article: they make articles on anything look alike.
func Bare(text string) string {
	if !strings.Contains(text, "Comments URL: https://news.ycombinator.com/") && !strings.HasPrefix(text, "Article URL: ") {
		return text
	}
	return strings.TrimSpace(hnLines.ReplaceAllString(text, ""))
}
