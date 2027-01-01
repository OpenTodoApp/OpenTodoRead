package content

import (
	"bytes"
	"encoding/json"
	"strings"

	"golang.org/x/net/html"
)

// What a page says of who may read its article.
const (
	AccessPaid = "paid" // those who pay
	AccessFree = "free" // anyone
)

// Access is what a web page declares of who may read its article: AccessPaid, AccessFree, or empty when it says nothing.
// Sites with a paywall declare it for search engines: isAccessibleForFree of schema.org, in JSON-LD or on an element, or
// article:content_tier. Nothing else is looked at: a button to subscribe is on free pages too. A page that says both is paid.
func Access(page []byte) string {
	said := ""
	hear := func(access string) {
		if access == AccessPaid || said == "" {
			said = access
		}
	}
	z := html.NewTokenizer(bytes.NewReader(page))
	for said != AccessPaid {
		switch z.Next() {
		case html.ErrorToken:
			return said
		case html.StartTagToken, html.SelfClosingTagToken:
			t := z.Token()
			attrs := map[string]string{}
			for _, a := range t.Attr {
				attrs[a.Key] = a.Val
			}
			switch {
			case t.Data == "script" && strings.Contains(strings.ToLower(attrs["type"]), "ld+json"):
				if z.Next() == html.TextToken {
					hear(declared(z.Text()))
				}
			case strings.EqualFold(attrs["itemprop"], "isAccessibleForFree"):
				hear(freeOrPaid(attrs["content"]))
			case t.Data == "meta" && (attrs["property"] == "article:content_tier" || attrs["name"] == "article:content_tier"):
				switch strings.ToLower(strings.TrimSpace(attrs["content"])) {
				case "locked":
					hear(AccessPaid)
				case "free":
					hear(AccessFree)
				}
			}
		}
	}
	return said
}

// declared is Access of a block of JSON-LD.
func declared(data []byte) string {
	// Many sites leave line breaks inside their strings, which JSON does not allow.
	data = bytes.Map(func(r rune) rune {
		if r < ' ' {
			return ' '
		}
		return r
	}, data)
	var v any
	if json.Unmarshal(data, &v) != nil {
		return ""
	}
	return accessOf(v, 0)
}

// accessOf looks in the things a block describes, and in the parts of the article, where some sites say it alone. What
// they only mention, such as a video or another article, has an access of its own.
func accessOf(v any, depth int) string {
	if depth > 5 {
		return ""
	}
	said := ""
	switch v := v.(type) {
	case []any:
		for _, one := range v {
			if a := accessOf(one, depth+1); a == AccessPaid || said == "" {
				said = a
			}
		}
	case map[string]any:
		if isMedia(v["@type"]) {
			return ""
		}
		said = freeOrPaid(v["isAccessibleForFree"])
		for _, in := range []string{"@graph", "mainEntity", "hasPart"} {
			if a := accessOf(v[in], depth+1); a == AccessPaid || said == "" {
				said = a
			}
		}
	}
	return said
}

// isMedia says whether a type of schema.org is that of a picture, a video or a sound.
func isMedia(kind any) bool {
	switch kind := kind.(type) {
	case string:
		return strings.HasSuffix(kind, "Object")
	case []any:
		for _, k := range kind {
			if isMedia(k) {
				return true
			}
		}
	}
	return false
}

// freeOrPaid reads a value of isAccessibleForFree, which sites write as true, "True" or "http://schema.org/True".
func freeOrPaid(v any) string {
	switch v := v.(type) {
	case bool:
		if v {
			return AccessFree
		}
		return AccessPaid
	case string:
		v = strings.ToLower(strings.TrimSpace(v))
		switch v[strings.LastIndexByte(v, '/')+1:] {
		case "true":
			return AccessFree
		case "false":
			return AccessPaid
		}
	}
	return ""
}
