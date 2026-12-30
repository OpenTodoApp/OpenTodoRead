// Package opml reads and writes OPML, the list of feeds every reader can import and export.
package opml

import (
	"bytes"
	"encoding/xml"
	"errors"
	"strings"
	"time"

	"golang.org/x/net/html/charset"
)

// Entry is one feed of a list.
type Entry struct {
	URL, Title, SiteURL, Folder string
	// List is the path of the links followed on a page without a feed, as Read writes it: other readers leave it out.
	List string
	// Watch is the part of a page followed for what changes in it, written the same way.
	Watch string
}

const namespace = "https://read.open-todo.app/opml"

type outline struct {
	Text     string `xml:"text,attr"`
	Title    string `xml:"title,attr,omitempty"`
	Type     string `xml:"type,attr,omitempty"`
	XMLURL   string `xml:"xmlUrl,attr,omitempty"`
	HTMLURL  string `xml:"htmlUrl,attr,omitempty"`
	List     string `xml:"read:list,attr,omitempty"`
	ListRead string `xml:"https://read.open-todo.app/opml list,attr,omitempty"`
	// The same for a watched part.
	Watch     string    `xml:"read:watch,attr,omitempty"`
	WatchRead string    `xml:"https://read.open-todo.app/opml watch,attr,omitempty"`
	Outlines  []outline `xml:"outline"`
}

type document struct {
	XMLName xml.Name `xml:"opml"`
	Version string   `xml:"version,attr"`
	Read    string   `xml:"xmlns:read,attr,omitempty"`
	Note    string   `xml:",comment"`
	Head    struct {
		Title       string `xml:"title"`
		DateCreated string `xml:"dateCreated,omitempty"`
	} `xml:"head"`
	Body struct {
		Outlines []outline `xml:"outline"`
	} `xml:"body"`
}

// ErrNotOPML says that the file is not an OPML list.
var ErrNotOPML = errors.New("not an OPML file")

// MaxEntries is the most feeds read from one file.
const MaxEntries = 5000

// Parse lists the feeds of an OPML file. A feed inside an outline without an address is in that folder; deeper
// folders are named by their path, "Tech / Go".
func Parse(body []byte) ([]Entry, error) {
	d := xml.NewDecoder(bytes.NewReader(body))
	d.Strict = false
	d.CharsetReader = charset.NewReaderLabel
	var doc document
	if err := d.Decode(&doc); err != nil || doc.XMLName.Local != "opml" {
		return nil, ErrNotOPML
	}
	var all []Entry
	seen := map[string]bool{}
	var walk func([]outline, string)
	walk = func(list []outline, folder string) {
		for _, o := range list {
			if len(all) >= MaxEntries {
				return
			}
			name := strings.TrimSpace(firstOf(o.Title, o.Text))
			if u := strings.TrimSpace(o.XMLURL); u != "" {
				if !seen[u] {
					seen[u] = true
					all = append(all, Entry{URL: u, Title: name, SiteURL: strings.TrimSpace(o.HTMLURL), Folder: folder, List: strings.TrimSpace(o.ListRead), Watch: strings.TrimSpace(o.WatchRead)})
				}
				continue
			}
			sub := name
			if folder != "" && name != "" {
				sub = folder + " / " + name
			} else if name == "" {
				sub = folder
			}
			walk(o.Outlines, sub)
		}
	}
	walk(doc.Body.Outlines, "")
	return all, nil
}

func firstOf(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

// Write makes an OPML file of entries, grouped by folder in their order. note, if any, is a comment at its top.
func Write(title, note string, entries []Entry, now time.Time) ([]byte, error) {
	var doc document
	doc.Version = "2.0"
	if note != "" {
		doc.Note = " " + note + " "
	}
	doc.Head.Title = title
	doc.Head.DateCreated = now.UTC().Format(time.RFC1123Z)
	folders := map[string]int{}
	for _, e := range entries {
		o := outline{Text: e.Title, Title: e.Title, Type: "rss", XMLURL: e.URL, HTMLURL: e.SiteURL}
		if e.List != "" {
			o.Type, o.List, doc.Read = "link", e.List, namespace
		}
		if e.Watch != "" {
			o.Type, o.Watch, doc.Read = "link", e.Watch, namespace
		}
		if e.Folder == "" {
			doc.Body.Outlines = append(doc.Body.Outlines, o)
			continue
		}
		i, ok := folders[e.Folder]
		if !ok {
			i = len(doc.Body.Outlines)
			folders[e.Folder] = i
			doc.Body.Outlines = append(doc.Body.Outlines, outline{Text: e.Folder, Title: e.Folder})
		}
		doc.Body.Outlines[i].Outlines = append(doc.Body.Outlines[i].Outlines, o)
	}
	out, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), append(out, '\n')...), nil
}
