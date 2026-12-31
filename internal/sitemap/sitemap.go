// Package sitemap reads what a site says to those who go through its pages: its site maps (sitemaps.org) and its
// robots.txt. All of it is anyone's text: what it names is only a list of addresses to choose from.
package sitemap

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/xml"
	"io"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// maxAddresses is the most addresses read from one map: what the format allows.
const maxAddresses = 50_000

// Bounds for a site that means harm: the longest address, and the rules and maps read of a robots.txt.
const (
	maxAddress = 2048
	maxRules   = 500
	maxRuled   = 32 << 10 // bytes of the rules together: each address of a map is held to all of them
	maxMaps    = 60
)

// Read reads a site map: the pages it lists, or the other maps when it is an index. limit is the most bytes a
// compressed one may unpack to.
func Read(body []byte, limit int64) (pages, maps []string) {
	if bytes.HasPrefix(body, []byte("\x1f\x8b")) {
		z, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			return nil, nil
		}
		body, _ = io.ReadAll(io.LimitReader(z, limit)) // what came before the end is still a list
	}
	d := xml.NewDecoder(bytes.NewReader(body))
	d.Strict = false
	inMap := false
	for len(pages)+len(maps) < maxAddresses {
		token, err := d.Token()
		if err != nil {
			break
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		switch start.Name.Local {
		case "sitemap":
			inMap = true
		case "url":
			inMap = false
		case "loc":
			if strings.Contains(start.Name.Space, "image") || strings.Contains(start.Name.Space, "video") {
				continue
			}
			var loc string
			if d.DecodeElement(&loc, &start) != nil {
				continue
			}
			if loc = strings.TrimSpace(loc); len(loc) > maxAddress {
				continue
			}
			if inMap {
				maps = append(maps, loc)
			} else {
				pages = append(pages, loc)
			}
		}
	}
	return pages, maps
}

// Links are the addresses a web page at base links to.
func Links(page []byte, base string) (all []string) {
	at, err := url.Parse(base)
	if err != nil {
		return nil
	}
	z := html.NewTokenizer(bytes.NewReader(page))
	for len(all) < maxAddresses {
		switch z.Next() {
		case html.ErrorToken:
			return all
		case html.StartTagToken:
			name, more := z.TagName()
			if string(name) != "a" {
				continue
			}
			for more {
				var key, value []byte
				key, value, more = z.TagAttr()
				if string(key) != "href" {
					continue
				}
				if u, err := at.Parse(strings.TrimSpace(string(value))); err == nil && (u.Scheme == "http" || u.Scheme == "https") && len(value) <= maxAddress {
					u.Fragment, u.RawFragment = "", ""
					all = append(all, u.String())
				}
			}
		}
	}
	return all
}

// Robots is what a robots.txt asks of a reader.
type Robots struct {
	// Maps are the addresses of the site's maps, and Delay the time it wants between two pages.
	Maps  []string
	Delay time.Duration
	rules []rule
}

type rule struct {
	allow bool
	path  string
}

// ReadRobots reads a robots.txt for the reader named agent: the rules under its name, or those for everyone.
func ReadRobots(body []byte, agent string) *Robots {
	r := &Robots{}
	type group struct {
		rules []rule
		size  int
		delay time.Duration
	}
	groups := map[string]*group{}
	var names []string // of the group being read
	ruled := false     // a rule was read since the last name
	lines := bufio.NewScanner(bytes.NewReader(body))
	for lines.Scan() {
		line, _, _ := strings.Cut(strings.TrimPrefix(lines.Text(), "\ufeff"), "#")
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		switch key = strings.ToLower(strings.TrimSpace(key)); key {
		case "sitemap":
			if len(r.Maps) < maxMaps && len(value) <= maxAddress {
				r.Maps = append(r.Maps, value)
			}
		case "user-agent":
			if ruled {
				names, ruled = nil, false
			}
			name := strings.ToLower(value)
			if name != strings.ToLower(agent) && name != "*" || slices.Contains(names, name) {
				continue
			}
			names = append(names, name)
			if groups[name] == nil {
				groups[name] = &group{}
			}
		case "allow", "disallow", "crawl-delay":
			ruled = true
			for _, n := range names {
				g := groups[n]
				if key == "crawl-delay" {
					if secs, err := strconv.ParseFloat(value, 64); err == nil && secs > 0 && secs < 1e6 {
						g.delay = time.Duration(secs * float64(time.Second))
					}
				} else if value != "" && len(g.rules) < maxRules && len(value) <= maxAddress && g.size+len(value) <= maxRuled { // an empty Disallow forbids nothing
					g.size += len(value)
					g.rules = append(g.rules, rule{key == "allow", value})
				}
			}
		}
	}
	g := groups[strings.ToLower(agent)]
	if g == nil {
		g = groups["*"]
	}
	if g != nil {
		r.rules, r.Delay = g.rules, g.delay
	}
	return r
}

// Allows says whether the page at u may be read: the longest rule that fits decides.
func (r *Robots) Allows(u *url.URL) bool {
	at := u.EscapedPath()
	if at == "" {
		at = "/"
	}
	if u.RawQuery != "" {
		at += "?" + u.RawQuery
	}
	longest, allowed := -1, true
	for _, rule := range r.rules {
		if n := len(rule.path); (n > longest || n == longest && rule.allow) && fits(rule.path, at) {
			longest, allowed = n, rule.allow
		}
	}
	return allowed
}

// fits says whether a path starts as a rule says, where * is anything and a $ at the end is the end.
func fits(rule, at string) bool {
	rule, end := strings.CutSuffix(rule, "$")
	parts := strings.Split(rule, "*")
	if !strings.HasPrefix(at, parts[0]) {
		return false
	}
	at = at[len(parts[0]):]
	for i, part := range parts[1:] {
		if end && i == len(parts)-2 {
			return strings.HasSuffix(at, part)
		}
		j := strings.Index(at, part)
		if j < 0 {
			return false
		}
		at = at[j+len(part):]
	}
	return !end || at == ""
}

// Host is the host of an address as sites are told apart: without www.
func Host(u *url.URL) string { return strings.TrimPrefix(strings.ToLower(u.Host), "www.") }

// Query is what an address asks, without what only says where it was found.
func Query(u *url.URL) string {
	return strings.Join(slices.DeleteFunc(strings.Split(u.RawQuery, "&"), func(p string) bool { return strings.HasPrefix(p, "utm_") }), "&")
}

// Articles tells the articles of a site from its other pages, by the addresses of some of them: those built alike.
type Articles struct {
	host   string
	shapes map[string]bool
}

var number = regexp.MustCompile(`^[0-9][0-9.-]*$`)

var months = []string{"jan", "january", "feb", "february", "mar", "march", "apr", "april", "may", "jun", "june", "jul", "july", "aug", "august",
	"sep", "sept", "september", "oct", "october", "nov", "november", "dec", "december"}

// shape is how an address is built: its folders, a number for each that is a date, and what it ends with. Nil when it
// is the site itself, or asks something of a program.
func shape(u *url.URL) []string {
	parts := strings.FieldsFunc(u.Path, func(r rune) bool { return r == '/' })
	if len(parts) == 0 || Query(u) != "" {
		return nil
	}
	for i, p := range parts {
		switch {
		case i == len(parts)-1:
			ext := path.Ext(p)
			if len(ext) > 6 || number.MatchString(strings.TrimPrefix(ext, ".")) {
				ext = "" // the end of a title, not a kind of file
			}
			parts[i] = "*" + ext
		case number.MatchString(p) || slices.Contains(months, strings.ToLower(p)):
			parts[i] = "#"
		}
	}
	return parts
}

// Like learns from the addresses of articles of a site. Nil when they say too little to tell others by.
func Like(addresses []string) *Articles {
	hosts := map[string]int{}
	var read []*url.URL
	for _, address := range addresses {
		if u, err := url.Parse(address); err == nil && u.Host != "" && shape(u) != nil {
			read = append(read, u)
			hosts[Host(u)]++
		}
	}
	a := &Articles{shapes: map[string]bool{}}
	for h, n := range hosts {
		if n > hosts[a.host] || n == hosts[a.host] && h < a.host {
			a.host = h
		}
	}
	counts := map[string]int{}
	folders := map[string]map[string]bool{} // the names a folder has, by the shape without it
	for _, u := range read {
		if Host(u) != a.host {
			continue
		}
		parts := shape(u)
		counts[strings.Join(parts, "/")]++
		for i, p := range parts[:len(parts)-1] {
			if p == "#" {
				continue
			}
			parts[i] = "?"
			any := strings.Join(parts, "/")
			parts[i] = p
			if folders[any] == nil {
				folders[any] = map[string]bool{}
			}
			folders[any][p] = true
		}
	}
	least := 2 // one address alone may be a page that is no article
	if hosts[a.host] < 4 {
		least = 1
	}
	for s, n := range counts {
		if n >= least {
			a.shapes[s] = true
		}
	}
	for s, names := range folders {
		if len(names) >= 3 { // a subject or a series: another name is one too
			a.shapes[s] = true
		}
	}
	if len(a.shapes) == 0 {
		return nil
	}
	return a
}

// Has says whether the page at u looks like one of the articles.
func (a *Articles) Has(u *url.URL) bool {
	parts := shape(u)
	if parts == nil || Host(u) != a.host {
		return false
	}
	if a.shapes[strings.Join(parts, "/")] {
		return true
	}
	for i, p := range parts[:len(parts)-1] {
		if p == "#" {
			continue
		}
		parts[i] = "?"
		if a.shapes[strings.Join(parts, "/")] {
			return true
		}
		parts[i] = p
	}
	return false
}
