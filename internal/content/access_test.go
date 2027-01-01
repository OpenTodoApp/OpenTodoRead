package content

import (
	"strings"
	"testing"
)

func TestAccess(t *testing.T) {
	ld := func(s string) string {
		return `<html><head><script type="application/ld+json">` + s + `</script></head><body><p>Text</p></body></html>`
	}
	for name, c := range map[string]struct{ page, want string }{
		"nothing":               {page, ""},
		"a button to subscribe": {`<body><a class="paywall" href="/subscribe">Subscribe to read on</a></body>`, ""},
		"false":                 {ld(`{"@type":"NewsArticle","isAccessibleForFree":false}`), AccessPaid},
		"true":                  {ld(`{"@type":"NewsArticle","isAccessibleForFree":true}`), AccessFree},
		"a word":                {ld(`{"@type":["NewsArticle","Article"],"isAccessibleForFree":"False"}`), AccessPaid},
		"an address":            {ld(`{"@type":"Article","isAccessibleForFree":"http://schema.org/True"}`), AccessFree},
		"in a list":             {ld(`[{"@type":"Organization"},{"@type":"NewsArticle","isAccessibleForFree":false}]`), AccessPaid},
		"in a graph":            {ld(`{"@graph":[{"@type":"WebPage"},{"@type":"Article","isAccessibleForFree":false}]}`), AccessPaid},
		"only its part":         {ld(`{"@type":"NewsArticle","hasPart":{"@type":"WebPageElement","isAccessibleForFree":"False","cssSelector":".text"}}`), AccessPaid},
		"a line break inside":   {ld("{\"@type\":\"Article\",\"headline\":\"One\nTwo\",\"isAccessibleForFree\":false}"), AccessPaid},
		"a free video in it":    {ld(`{"@type":["CreativeWork","VideoObject"],"isAccessibleForFree":true}`) + ld(`{"@type":"NewsArticle","isAccessibleForFree":false}`), AccessPaid},
		"a paid video alone":    {ld(`{"@type":"VideoObject","isAccessibleForFree":false}`), ""},
		"another article":       {ld(`{"@type":"NewsArticle","isAccessibleForFree":true,"citation":{"@type":"Article","isAccessibleForFree":false}}`), AccessFree},
		"broken":                {ld(`{"isAccessibleForFree":false`), ""},
		"deep":                  {ld(strings.Repeat(`[`, 5000) + strings.Repeat(`]`, 5000)), ""},
		"locked":                {`<head><meta property="article:content_tier" content="locked"></head>`, AccessPaid},
		"metered":               {`<head><meta property="article:content_tier" content="metered"></head>`, ""},
		"tier free":             {`<head><meta name="article:content_tier" content="free"/></head>`, AccessFree},
		"on an element":         {`<article itemscope><meta itemprop="isAccessibleForFree" content="false"></article>`, AccessPaid},
		"both":                  {`<meta property="article:content_tier" content="free">` + ld(`{"@type":"Article","isAccessibleForFree":false}`), AccessPaid},
		"in a comment":          {`<!-- <meta property="article:content_tier" content="locked"> -->`, ""},
	} {
		if got := Access([]byte(c.page)); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}
