// Command otr reads OpenTodo Read from a terminal: the sources, the articles, an article's text, marking and saving,
// and questions to the AI. It signs in with a token made in Settings → Connected apps.
//
//	otr login https://read.example.com otr_…
//	otr list                 unread articles
//	otr read 42              one article as text
//	otr mark 42 43           mark read
//	otr edition              the edition: stories first
//	otr ask "what was said about SQLite?"
//	otr today                your five of today
//	otr keep 42 -category Tecnologia/Database
//	otr skill                the guide for an AI agent
package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/skills"
)

const usage = `otr reads OpenTodo Read from a terminal.

  otr login URL TOKEN      remember the server and a token from Settings → Connected apps
  otr whoami               who the token signs in as
  otr sources [-care GROUP]   the sources you follow: articles last week, opened in 30 days, care group
      GROUP: broken (fetch fails), quiet (nothing in 30 days), never (never opened),
      noisy (a lot, hardly opened), loved
  otr sources -mend [ID…]   try the broken ones again, or these, and look for their new address on their site
  otr sources -tidy [-all]  a folder for each source without one, by what it writes; -all moves them there
  otr sources ID… -folder NAME | -every MIN | -weight N | -pages WHEN | -text-service URL | -proxy on|off | -notify on|off | -archive on|off | -unfollow   one change to many sources
      -every 15, 30, 60, 180, 360, 720, 1440 or 0 (your default); -weight -2..2 (room in your five);
      -pages opened (default), always or never: when articles are read whole from their own pages;
      -text-service asks a service of yours for their whole text before their own page, such as
      'https://text.example.com/?url={url}', where {url} is the article's address; off for none;
      -proxy on reads them through the server's proxy (OTR_PROXY), off directly;
      -notify on tells every new article to the devices you allowed in the app, Settings › Notifications;
      -archive on brings in all the older articles the site still gives and keeps them, off keeps the newest 500
  otr sources -arrange [FOLDER[:ID,ID…]]…   your own order: these folders first, and in each these sources first (a source
                           goes into the folder it is named in; :ID,ID are those in none); alone, all by name again
  otr sources ID -login NAME | -no-login   the name and password its site asks for, or forget them; the password is
                           asked for, or read from standard input, never an argument
  otr preview URL          what a site or feed would bring, without following it; of a page without a feed, the
                           parts that may be its articles, each with the path that follows it (-list PATH looks at one)
  otr find WORDS [-in LANGUAGE]   new sites on the web about a subject, with the search engine set up in Settings ›
                           Search; -in en, it, uk or ru. otr find -refuse URL never proposes one again
  otr follows ACCOUNT [-only NAME,… | -all] [-folder NAME]   whom an account of Bluesky (@name.bsky.social) or
      Mastodon (@name@server) follows; -only follows these, -all every one
  otr starters [SUBJECT] [-all]   a few sources on each of some subjects, chosen by hand, to start from: -all follows those of
                           one; -in it lists those in Italian first
  otr preview URL -watch page   what can be watched of a page for changes: its price, all its text or, with -words TEXT, the
                           piece that has the words. otr add URL -watch PART then brings an article for each change
                           (-notify on tells your devices too)
  otr add URL [-folder NAME] [-list PATH]   follow a site or a feed; -list follows a page without a feed by that part
      -login NAME, here and in preview, when the site asks for a name and a password
  otr add URL… | -file FILE [-folder NAME]   many at once: the addresses given, or all those in a file: an OPML file, the
                           bookmarks of a browser, any text (- reads standard input). otr preview takes the same and only shows them
  otr list [flags] [words] articles, newest first: unread by default, or those with the words
      -all -source ID -folder NAME -label NAME -n 20
      -show recent|toread|read|new   the lists of your library: what you touched, the last first; what you put off or left
            before its end; what you read; what you never opened. Each says where the article is
      -months the months it has articles of, with how many; -month 2026-03 begins there and goes back
      -order oldest from the first one, to read a blog or a series as it was written; chosen as the app lists it
      -order oldest|newest and -show unread|all|read, with -remember and -source or -folder: the app lists it so from now on
      a search, here and in otr watch and otr memory, goes in single quotes when it says more than words:
      otr list 'apple -recipe "vision pro" title:review author:gruber source:verge'
      ("exact words", -word to leave out, title: author: source: to look only there)
      otr list 'kind:podcast minutes:<30 is:unread after:7d'
      (also before:2026-12-01, minutes:>20, minutes:5-15, is:read, is:later, is:kept, is:started, is:new, and a dash before any)
  otr read ID              an article as plain text, whole: from its own page when its feed cuts it
      -page reads the page anyway, or an episode's transcript; -feed goes back to the feed's text
      -changes shows what changed since it came out: [-gone-] and {+new+}
      -continue starts where you stopped, in the app or as -stopped N says, a character of the text (0 starts over)
  otr read ID -o FILE      the original of what came from a file: a book, a PDF
  otr mark ID…  [-unread]  mark read, or unread
      -state new|started|read|skipped   where it is: as if never opened, to finish, read, or set aside without reading
  otr change DO ID…        one change to many articles: read, new (as if never opened), later [-until WHEN], skip,
                           keep [-category PATH], label NAME, unlabel NAME
  otr change DO -source ID | -folder NAME | -label NAME | -show LIST [-not ID]…   the same for everything in a list, unread
                           unless -show says otherwise; -preview only says how many
  otr change label NAME kept:ID… | unlabel NAME kept:ID… | forget ID…   the same for what is kept, by its own number;
                           forget takes it out of your memory, with its highlights
  otr change undo CODE     takes the last one back, with the code it printed
  otr later                what you put off, with when it comes back
  otr later ID… [-until tonight|tomorrow|weekend|someday|TIME]   put off for later (someday by default);
                           -until "" takes them back
  otr later ADDRESS…       put any web page in what you read later (-file PAGE.html: as you have it, without asking its site;
                           -transcript FILE: what is said in its video, as WebVTT, SubRip or text)
  otr later FILE…          a book or a document to read later: EPUB, PDF, Word (.docx),
                           Markdown, text, HTML or a picture, up to 50 MB
  otr halfway              what you started and left before its end, to hear or to read
  otr sitting MINUTES [-for read|listen|both] [-speed 1.5] [-voice]   what fits in the time you have, in order: what you
                           began, put off or lined up first. -voice lets articles be among what you listen to
  otr explore              something beyond your five: one article from a source you seldom open, and two a folder
  otr pins                 the places at hand in the app's sidebar, in their order
  otr pins -pin | -rm KIND:NAME   pin one, or take it off; KIND is source or watcher (with its ID), folder or label
  otr listen               podcast episodes half heard, with where each continues; -unread for the new ones
  otr transcript ID        whether what is said in an episode is written, or what would write it
  otr transcript ID -write | -stop  has your speech-to-text model write it (the sound goes there), or stops
  otr sound ID             whether an article has a sound made by the voice you set up, or what it would take
  otr sound ID -make | -remove  has that voice say it (the text goes there), or stops it and removes it
  otr queue                what is lined up to hear, episodes and articles, the next one first
  otr queue ID… [-next | -remove]   line these up at the end, or at the start; -remove takes them out, which does not mark
                           them heard
  otr queue -fill MINUTES  line up episodes that fit in that time, those half heard first; -clear empties the queue
  otr listen ID -at 31:20 | -done   where to go on from in an episode (0 starts over), or heard to the end
  otr label NAME ID… [-undo]   put a label (a collection) on articles, or take it off
  otr labels [-keep NAME]  your labels, with how many unread; a temporary one was made by the AI, -keep makes it yours
  otr labels -make NAME [-hue COLOR]   an empty one; a name such as Technology/Databases puts it inside another
  otr labels -rename NAME NEW | -merge NAME INTO   another name, with all that is in it and below it; or two become one
  otr labels -hue COLOR NAME | -arrange [NAME]… | -remove NAME   its colour; your order, by name again without names; or
                           take it away, which keeps every article. Each prints how to take it back
  otr tidy                 what you kept or put off and never filed, in groups that belong together, and where
  otr tidy ID|kept:ID…     the collections where these belong
  otr collect ID… [-undo]  have the AI put articles in the labels they belong in (needs the AI set up);
                           -undo takes off every label the AI put on them
  otr share                the labels you share as a feed, with their addresses
  otr share NAME [-whole=true|false] [-renew] [-stop]   share a label (a collection) as an Atom feed, and print its
                           address: whoever has it reads the feed. It has excerpts and links; -whole has whole articles,
                           for your own use. -renew makes a new address and ends the old one; -stop ends the feed
  otr share -kept ID [-renew] [-stop]   share a page with the title, the link, your highlights and your notes of
                           something kept, never its text, and print its address: whoever has it reads the page
  otr summary ID [-in LANGUAGE] [-again]   a short summary of an article (needs the AI set up); -in es (or
                           another code), or original (the article's own), wins over a language named in your
                           instructions, -again writes it once more
  otr translate ID [-in LANGUAGE]   an article in your language, or in the one you give (es, de, pt-BR, …), by your AI;
                           made once and kept
  otr explain ID WORDS…    what these words of an article mean there (needs the AI set up); -translate translates them
                           (-in LANGUAGE into another), -question TEXT asks something about them; -kept ID WORDS… for something kept
  otr summary [-prompt TEXT]   the instructions the AI gets for a summary; -prompt changes them, -prompt "" goes back
                           to Read's own
  otr wait [MINUTES]       how long Read waits for your AI to answer: 3, 10, 30 or 60 minutes, for a slow model at home
  otr fetch [SOURCE_ID]    fetch your sources now, or one
  otr add URL              follow a site or a feed
  otr edition [-done]      today's edition: the news most sources cover first; -done marks it read
  otr watch                your watchers, with how many articles are new
  otr watch WORDS          watch for articles with these words from now on
  otr watch -news ID       what a watcher found since you last looked, then marks it seen
  otr watch ID -notify on|off   whether a watcher notifies the devices you allowed in the app, Settings › Notifications;
  otr watch -web on WORDS  the same on the whole web too: three searches a day, with the engine you set up in the app
  otr watch ID -web on|off whether a watcher looks there
  otr watch -devices       those devices
  otr mute                 the subjects you muted, until when, and how many articles each hides
  otr mute -for day|week|month|always WORDS   keep a subject out of your lists and your five for a while (a week by
                           default), written as a search; -preview only says what would leave. What you opened, kept or
                           put off stays, and otr list finds the rest by WORDS
  otr mute -end ID         end a mute now: what it hid comes back
  otr ask QUESTION         an answer from what you follow, with its sources (needs the AI set up)
  otr rules                your rules, with how many articles each caught
  otr rules -field title|text|author|any -action read|keep|label [-label NAME] [-source ID] WORD… [-not WORD]…
                           add a rule; with -preview, only what it would have caught in 30 days; -change ID changes one;
                           -not leaves out the articles with that word (-not "" empties them when changing);
                           '"C++"', in quotes, is found only as it is written, not inside longer words
  otr rules -if FIELD=VALUE[,VALUE]… -do ACTION   a rule with more to it: repeat -if for conditions that must all be
                           met, -do for more actions. FIELD is title, text, author, any, source, folder, kind (article,
                           podcast, newsletter), longer or shorter (minutes); not-FIELD is none of these. ACTION is read,
                           keep, label=NAME or later[=tomorrow|weekend|someday]. With -preview and -change ID too
                           about="WHAT IT IS ABOUT", in your words, has your AI read every article to judge it;
                           paid=yes takes what its own site says is behind a paywall, paid=no the rest: Read looks at the page
                           of each article that meets the other conditions, so name a source or a folder
  otr rules -say SENTENCE  a rule written by your AI from your own words: shown, not saved, with the command that adds it
  otr rules -pause ID      stop a rule without removing it; -resume ID starts it again, on what arrives from then on
  otr rules -rm ID         remove a rule
  otr rules -suggestions   rules suggested by what you skip; -dismiss KEY to say no to one
  otr today [-again]       your five of today, with why each was chosen; -again chooses anew
  otr today -days N        chosen anew from what arrived in the last N days, such as after a holiday; after more than
                           three days away Today does so by itself. -again then gives the next five of those days
  otr today -skip-rest     skips the rest of those days, but what you put off, began or kept; it says how to undo
  otr today -prompt TEXT   how you want them chosen (the AI reads it); -prompt "" chooses by your signals only
  otr today -pick ID:WHY…  choose them yourself (or as an agent), best first
  otr today -more ID / -less ID   correct a choice: more like this, or less (it gives its place to the next)
  otr today -proposals     what your corrections suggest; -accept KEY or -refuse KEY to answer
  otr today -try TEXT      the five it would choose today by TEXT, saving nothing; -try "" tries the saved one
  otr today -draft         your prompt rewritten by the AI with your corrections (a draft: save it with -prompt)
  otr today -how           how your five are chosen: each signal's weight, what your corrections taught it
  otr today -weigh covered=1.5,recent=0   weigh signals from 0 (off) to 2 (twice): covered, echo, taste, rule, recent
  otr front                your front pages: pages like Today that you make for a theme, chosen anew every day
  otr front ID [-more]     the articles of one (by its id or its name); -more adds the next few
  otr front -add NAME -about TEXT | -word W… | -source ID… | -folder NAME… | -collection NAME… [-not W…] [-either]
                           make one: what it is about, in your words; words to look for, each written as a search; or
                           where its articles come from. With a subject and places, articles fit both; -either, one of
                           the two. -not leaves out what says a word
  otr front -change ID …   the same flags for what changes, and -name; an empty one (-word "") empties it
  otr front -preview …     what a page would hold now, saving nothing; with -change ID, that page with the changes
  otr front -rm ID         remove a page; its articles stay where they are
  otr table                your tables: free spaces where you lay out articles, highlights and notes
  otr table ID [-text]     what is on one (by its id or its name), group by group; -text, your text as Markdown with its
                           sources, or a draft of it from the table; -offers [-q WORDS] what you have that is close to it
  otr table -new NAME [-lay ID…] [-kept ID…] [-mark ID…] [-collection NAME] [-highlights]
                           make one, with articles, kept things, highlights or a collection on it
  otr table ID -lay ID… [-note TEXT]… [-heading TEXT]… [-off CARD]… [-name NAME] [-arrange meaning|links]
                           lay more on it, write on it, take a card off, or put it in order; -kept, -mark and -collection too
  otr table -rm ID         remove a table with its notes and its text, for good
  otr keep ID|ADDRESS… [-category PATH]   keep articles, or any web page by its address, for good in your memory, in a
                           collection like Tecnologia/Database
  otr import FILE [FILE] [-preview]   bring in what you saved in Pocket or Omnivore (the .zip it gave you, or a .csv
                           from Pocket's), or highlighted on a Kindle (My Clippings.txt) or in Readwise (its .csv);
                           a whole Reader library is its .csv and its .zip, given together;
                           -preview only says what is in it. Texts that are not in the file are read from
                           their pages later, slowly
  otr import               how many of them still wait for their text
  otr memory [words] [-category COLLECTION] [-no-article]   what you kept: newest first, or with words what speaks of
                           them best first, by words and meaning, in any language; -category - for what is in no
                           collection, -no-article only web pages and books, which are no article of a source
  otr kept ID              something kept, as text, with your highlights and notes
  otr categories           the collections of what you kept, with how much each holds; otr labels has them all
  otr export [-markdown] [-o FILE]   your whole memory, with text, highlights and notes, to a file: JSON, or with
                           -markdown a zip of .md files by category (read-memory-DATE.json or .zip by default)
  otr export -into FOLDER  the same .md files in a folder, such as one of Obsidian; run it again and only what changed
                           is written. A file you changed there is left as it is
  otr place ID… -category PATH   put kept things in a collection, web pages and books too
  otr order                order your memory now: place what is not placed, link it, find news about it
  otr highlights [-category PATH]   a few of your highlights to go back to, others every day
  otr highlights -soon ID | -later ID | -never ID   how soon one comes back: in a week, in a month and then each time
                           twice as long, or not again
  otr highlights -ask ID QUESTION   what to ask you before it is shown ("" asks nothing); -rm ID takes one away
  otr highlight KEPT-ID WORDS…   highlight words of something kept, as they are in its text
  otr echoes               new articles that follow up something you kept
  otr know [-ai] SUBJECT   what you know of a subject: what you kept, your highlights and notes, when, what is new
                           -ai adds a short answer from what you kept, with its citations (needs the AI set up)
  otr opentodo             your link to OpenTodo: what goes there, what came back lately
  otr opentodo ID…         send articles to OpenTodo now, as a task each or into the digest
  otr opentodo -sync       bring both sides together now: done there is read here, and back
  otr opentodo -moments later,five,kept -shape each|day|week -link read|original -project ID -back=BOOL -forth=BOOL
                           change what happens (linking is done in the app, in Settings › OpenTodo)
  otr services             the other services what you keep goes to by itself (Notion, a folder, an address of yours):
                           what goes, how much went and waits, what went wrong (connecting is done in the app)
  otr services NAME [-what all|marked] [-text=BOOL] [-sync]   for notion, folder or hook: what goes, all you keep or only
                           what has a highlight or a note, and whether with its text; -sync sends what waits now
  otr mail                 newsletters in your mailbox: who sends them, how often, which you follow
  otr mail -follow ADDR,… [-folder NAME] [-dismiss ADDR,…]   follow senders (their last 30 days come at once), or refuse them
  otr mail -address new|off   an address to subscribe with, whose senders are followed by themselves; new ends the one of before
  otr mail -check          read the mailbox now (connecting it is done in the app, on the Sources page)
  otr search [-use builtin|words]   what makes the vectors that search by meaning, and how many are made;
                           -use chooses (an external model, such as Ollama, is chosen in the app)
  otr backups              the backups of the server, newest first (downloaded in the app,
                           without the originals of books and documents, which are beside them on the server)
  otr backup               make a backup of the server now
  otr health               how the server is: speed, sizes, failing sources, background jobs
  otr atlas [NAME]         everything on a person, company or place your articles name: what you kept and highlighted,
                           the newest articles, the sources, the names beside it; without NAME, the names most have
                           (-kind person|org|place|topic), and with the start of one, those that have it
  otr atlas ID -is person|org|place|topic|none | -same ID | -apart | -hide | -unhide
                           what a name is, that it is the same as another or not any more, that it is not a name
  otr galaxy [THEME]       the themes your articles make by meaning, with how many are unread and kept; with its number,
                           the articles of a theme
  otr galaxy -label NAME   articles close to that collection and not in it, to file there with otr change label
  otr galaxy -sources      your sources by what they write about: the most alike, those that carry the same news, the
                           subjects only one or two write about and those they hardly write about
  otr stats [-period 7|30|365|all]   what came in, what you opened and kept, your sources, memory and AI, and what
                           stands out; nothing is counted outside your server
  otr stats -prices MODEL=IN:OUT…   what a million tokens in and out of each AI model cost you, to count the cost
  otr theme                how Read looks: the mode, the theme for light and the one for dark, and every theme
  otr theme ID…            use a theme for its side, such as nord; or system, light or dark for the mode
  otr theme -file FILE     add a theme exported from OpenTodo and use it; -rm ID removes one you added
  otr theme -folders on|off   the folders and sources in the app's sidebar, with how many articles are unread
  otr theme -five on|off      lists to read that stop every five articles; off, they go on
  otr theme -suggest on|off   the rules the app proposes above a list
  otr theme -read-at-end on|off   an article is marked read when its end is reached; off, only you mark it
  otr theme -five-first on|off   the app opens on the five of today; off, on every unread article by date
  otr theme -news-once on|off   news that several sources carry has one row in a list; off, every article has its own
  otr theme -welcome-back on|off   after days away, the five of today are chosen from all of them
  otr theme -advance on|off   Read, Later and Skip in an article open the next one; off, they go back to the list
  otr theme -read-on-next on|off   going to the next article marks read the one that was open
  otr theme -key NAME=KEY,KEY   a keyboard shortcut of the app, such as next=j,↓ or markRead=m,Shift+m; NAME= turns it off,
                           and -key reset goes back to the app's own
  otr mcp                  the settings for an MCP client, such as Claude
  otr skill [-mcp]         the guide for an AI agent that uses otr (or, with -mcp, the MCP server); no sign-in needed
  otr version              this otr's version

Every command takes -json for the server's answer as it is. OTR_URL and OTR_TOKEN override what login saved.
`

// version is set by the release build with -ldflags "-X main.version=…".
var version = "dev"

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "otr:", err)
		os.Exit(1)
	}
}

type config struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}

func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "otr", "config.json"), nil
}

func loadConfig() (config, error) {
	var c config
	if p, err := configPath(); err == nil {
		if raw, err := os.ReadFile(p); err == nil {
			_ = json.Unmarshal(raw, &c)
		}
	}
	if v := os.Getenv("OTR_URL"); v != "" {
		c.URL = v
	}
	if v := os.Getenv("OTR_TOKEN"); v != "" {
		c.Token = v
	}
	if c.URL == "" || c.Token == "" {
		return c, errors.New("not signed in: run otr login URL TOKEN, or set OTR_URL and OTR_TOKEN")
	}
	return c, nil
}

type client struct {
	config
	http *http.Client
}

// download saves the answer to a GET in a new file, without holding it in memory.
func (c *client) download(ctx context.Context, path, to string) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(c.URL, "/")+path, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("User-Agent", "otr/"+version)
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 300 {
		var e struct {
			Error struct{ Message string } `json:"error"`
		}
		_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&e)
		return 0, fmt.Errorf("%s: %s", resp.Status, e.Error.Message)
	}
	f, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600) // #nosec G304 G703 -- the person names the file on their own command line
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(f, resp.Body)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(to) // #nosec G703 -- the file this command just made
	}
	return n, err
}

func (c *client) call(ctx context.Context, method, path string, body, out any) error {
	kind, raw := "", []byte(nil)
	if body != nil {
		var err error
		if raw, err = json.Marshal(body); err != nil {
			return err
		}
		kind = "application/json"
	}
	for {
		// A slow AI is asked for again until it is done: no proxy holds a request open that long.
		if err := c.send(ctx, method, path, kind, bytes.NewReader(raw), out); !errors.Is(err, errWaiting) {
			return err
		}
	}
}

// errWaiting says that the server is still at work: the same request again waits for the same work.
var errWaiting = errors.New("the server is still at work")

// upload sends a file as it is, or two as a form.
func (c *client) upload(ctx context.Context, path string, files []string, out any) error {
	var open []*os.File
	for _, name := range files {
		f, err := os.Open(name) // #nosec G304 G703 -- the person names the file on their own command line
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		open = append(open, f)
	}
	var body io.Reader = open[0]
	kind := "application/octet-stream"
	if len(open) > 1 {
		r, w := io.Pipe()
		defer func() { _ = r.Close() }() // ends the writing when the server answers before all is sent
		form := multipart.NewWriter(w)
		body, kind = r, form.FormDataContentType()
		go func() {
			for _, f := range open {
				part, err := form.CreateFormFile("file", filepath.Base(f.Name()))
				if err == nil {
					_, err = io.Copy(part, f)
				}
				if err != nil {
					_ = w.CloseWithError(err)
					return
				}
			}
			_ = w.CloseWithError(form.Close())
		}()
	}
	slow := *c
	slow.http = &http.Client{Timeout: 30 * time.Minute, Transport: c.http.Transport} // a large file, and what is done with it
	return slow.send(ctx, http.MethodPost, path, kind, body, out)
}

// What is in front of a server may refuse a large file: Cloudflare takes 100 MB at once, an Nginx nobody set up 1 MB.
const (
	wholeMost    = 16 << 20 // files up to this are sent as they are
	largestPart  = 8 << 20
	smallestPart = 512 << 10
	partTries    = 6
)

// partPause is how long to wait before a part that was lost is sent again; longer each time.
var partPause = 500 * time.Millisecond

// bring sends files to bring in, large ones in parts first.
func (c *client) bring(ctx context.Context, path string, files []string, out any) error {
	uploads, err := c.sendParts(ctx, files)
	if err != nil {
		return err
	}
	if uploads == nil {
		return c.upload(ctx, path, files, out)
	}
	return c.call(ctx, http.MethodPost, path+"?uploads="+strings.Join(uploads, ","), nil, out)
}

// sendParts sends large files in parts, smaller where one is refused, and returns the names the server gave them. There are
// none when the files are small, or the server is of before it took parts.
func (c *client) sendParts(ctx context.Context, files []string) ([]string, error) {
	const path = "/api/v1/memory/import/parts"
	var all int64
	sizes := make([]int64, len(files))
	for i, name := range files {
		info, err := os.Stat(name) // #nosec G703 -- the person names the file on their own command line
		if err != nil {
			return nil, err
		}
		sizes[i] = info.Size()
		all += sizes[i]
	}
	if all <= wholeMost {
		return nil, nil
	}
	var names []string
	most := int64(largestPart)
	for i, file := range files {
		f, err := os.Open(file) // #nosec G304 G703 -- the person names the file on their own command line
		if err != nil {
			return nil, err
		}
		defer func() { _ = f.Close() }()
		var there struct {
			Upload string
			Size   int64
		}
		for failed := 0; there.Upload == "" || there.Size < sizes[i]; {
			to := path
			if there.Upload != "" {
				to = fmt.Sprintf("%s?upload=%s&at=%d", path, url.QueryEscape(there.Upload), there.Size)
			}
			// Held whole, so that the request says how large it is.
			part := make([]byte, min(most, sizes[i]-there.Size))
			if n, err := f.ReadAt(part, there.Size); n < len(part) {
				return nil, err
			}
			err := c.send(ctx, http.MethodPost, to, "application/octet-stream", bytes.NewReader(part), &there)
			if err == nil && there.Upload == "" {
				return nil, errors.New("something else answered in place of the server")
			}
			if err == nil {
				failed = 0
				continue
			}
			var no *refusal
			answered := errors.As(err, &no)
			if answered && len(names) == 0 && there.Upload == "" && (no.status == http.StatusNotFound || no.status == http.StatusMethodNotAllowed) {
				return nil, nil
			}
			large := answered && no.message == "" && no.status == http.StatusRequestEntityTooLarge
			failed++
			if ctx.Err() != nil || answered && !large && no.status < 500 || large && most == smallestPart || failed == partTries {
				return nil, err
			}
			most = max(smallestPart, most/2)
			if !large {
				time.Sleep(partPause << (failed - 1))
			}
		}
		names = append(names, there.Upload)
	}
	return names, nil
}

// refusal is an answer that is not what was asked for. It has no message when something in front of the server gave it.
type refusal struct {
	status        int
	line, message string
}

func (r *refusal) Error() string {
	if r.message != "" {
		return r.message
	}
	if r.status == http.StatusRequestEntityTooLarge {
		return "something in front of the server, such as a proxy, refused this for its size (" + r.line + ")"
	}
	return "the server answered " + r.line
}

func (c *client) send(ctx context.Context, method, path, kind string, body io.Reader, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.URL, "/")+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("User-Agent", "otr/"+version)
	req.Header.Set("Accept", "application/json")
	if method != http.MethodGet {
		req.Header.Set("Prefer", "respond-async")
	}
	if kind != "" {
		req.Header.Set("Content-Type", kind)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		var e struct {
			Error struct{ Message string } `json:"error"`
		}
		_ = json.Unmarshal(raw, &e) // a proxy's page is not JSON
		return &refusal{status: resp.StatusCode, line: resp.Status, message: e.Error.Message}
	}
	if resp.StatusCode == http.StatusAccepted && resp.Header.Get("Preference-Applied") != "" {
		return errWaiting
	}
	if out == nil || resp.StatusCode == http.StatusNoContent {
		return nil
	}
	if p, ok := out.(*json.RawMessage); ok {
		*p = raw
		return nil
	}
	return json.Unmarshal(raw, out)
}

type article struct {
	ID        int64    `json:"id"`
	Source    string   `json:"source"`
	URL       string   `json:"url"`
	Title     string   `json:"title"`
	Author    string   `json:"author"`
	Summary   string   `json:"summary"`
	Content   string   `json:"content"`
	Page      string   `json:"page"`
	Place     int      `json:"place"`
	Published string   `json:"published"`
	Edited    string   `json:"edited"`
	Paid      bool     `json:"paid"`
	Read      bool     `json:"read"`
	State     string   `json:"state"`
	Touched   string   `json:"touched"`
	Kept      int64    `json:"kept"`
	Labels    []string `json:"labels"`
	Versions  []struct {
		ID int64 `json:"id"`
	} `json:"versions"`
}

// fromPlace is a text from the paragraph that a character of it is in.
func fromPlace(text string, place int) string {
	r := []rune(text)
	if place <= 0 || place >= len(r) {
		return text
	}
	for place > 0 && r[place-1] != '\n' {
		place--
	}
	return string(r[place:])
}

func run(ctx context.Context, args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Fprint(out, usage)
		return nil
	}
	if len(args) == 1 && (args[0] == "version" || args[0] == "-version" || args[0] == "--version") {
		_, err := fmt.Fprintln(out, version)
		return err
	}
	cmd, args := args[0], args[1:]
	if cmd == "front" {
		return frontCommand(ctx, args, out)
	}
	if cmd == "table" {
		return tableCommand(ctx, args, out)
	}
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	asJSON := fs.Bool("json", false, "")
	forWhat := fs.String("for", "", "")
	speed := fs.Float64("speed", 0, "")
	voice := fs.Bool("voice", false, "")
	all := fs.Bool("all", false, "")
	only := fs.String("only", "", "")
	source := fs.String("source", "", "")
	label := fs.String("label", "", "")
	order := fs.String("order", "", "")
	remember := fs.Bool("remember", false, "")
	n := fs.Int("n", 20, "")
	undo := fs.Bool("undo", false, "")
	keepName := fs.String("keep", "", "")
	unread := fs.Bool("unread", false, "")
	show := fs.String("show", "", "")
	state := fs.String("state", "", "")
	keptID := fs.Int64("kept", 0, "")
	done := fs.Bool("done", false, "")
	news := fs.String("news", "", "")
	lastDays := fs.Int("days", 0, "")
	skipRest := fs.Bool("skip-rest", false, "")
	again := fs.Bool("again", false, "")
	inLanguage := fs.String("in", "", "")
	category := fs.String("category", "", "")
	var prompt *string
	fs.Func("prompt", "", func(v string) error { prompt = &v; return nil })
	var picks []string
	moreID := fs.Int64("more", 0, "")
	lessID := fs.Int64("less", 0, "")
	listProposals := fs.Bool("proposals", false, "")
	accept := fs.String("accept", "", "")
	refuse := fs.String("refuse", "", "")
	draft := fs.Bool("draft", false, "")
	var try *string
	fs.Func("try", "", func(v string) error { try = &v; return nil })
	how := fs.Bool("how", false, "")
	weigh := fs.String("weigh", "", "")
	care := fs.String("care", "", "")
	mend := fs.Bool("mend", false, "")
	tidy := fs.Bool("tidy", false, "")
	bySource := fs.Bool("sources", false, "")
	unfollow := fs.Bool("unfollow", false, "")
	var folder *string
	var every, weight *int
	fs.Func("folder", "", func(v string) error { folder = &v; return nil })
	fs.Func("every", "", func(v string) error { n, err := strconv.Atoi(v); every = &n; return err })
	fs.Func("weight", "", func(v string) error { n, err := strconv.Atoi(v); weight = &n; return err })
	var pages *string
	fs.Func("pages", "", func(v string) error { pages = &v; return nil })
	var textService *string
	fs.Func("text-service", "", func(v string) error {
		if v == "off" {
			v = ""
		}
		textService = &v
		return nil
	})
	var proxy *bool
	fs.Func("proxy", "", func(v string) error {
		if v != "on" && v != "off" {
			return errors.New("on or off")
		}
		on := v == "on"
		proxy = &on
		return nil
	})
	var notify *bool
	fs.Func("notify", "", func(v string) error {
		if v != "on" && v != "off" {
			return errors.New("on or off")
		}
		on := v == "on"
		notify = &on
		return nil
	})
	var archive *bool
	fs.Func("archive", "", func(v string) error {
		if v != "on" && v != "off" {
			return errors.New("on or off")
		}
		on := v == "on"
		archive = &on
		return nil
	})
	var web *bool
	fs.Func("web", "", func(v string) error {
		if v != "on" && v != "off" {
			return errors.New("on or off")
		}
		on := v == "on"
		web = &on
		return nil
	})
	devices := fs.Bool("devices", false, "")
	part := fs.String("list", "", "")
	watchPart := fs.String("watch", "", "")
	piece := fs.String("words", "", "")
	var login *string
	fs.Func("login", "", func(v string) error { login = &v; return nil })
	noLogin := fs.Bool("no-login", false, "")
	fromPage := fs.Bool("page", false, "")
	fromFeed := fs.Bool("feed", false, "")
	edits := fs.Bool("changes", false, "")
	goOn := fs.Bool("continue", false, "")
	placeAt := fs.Int("stopped", -1, "")
	fs.Func("pick", "", func(v string) error { picks = append(picks, v); return nil })
	sync := fs.Bool("sync", false, "")
	withAI := fs.Bool("ai", false, "")
	var until *string
	fs.Func("until", "", func(v string) error { until = &v; return nil })
	at := fs.String("at", "", "")
	field := fs.String("field", "any", "")
	action := fs.String("action", "", "")
	var except []string // nil: as they are
	fs.Func("not", "", func(v string) error { except = append(except, v); return nil })
	month := fs.String("month", "", "")
	months := fs.Bool("months", false, "")
	noArticle := fs.Bool("no-article", false, "")
	preview := fs.Bool("preview", false, "")
	say := fs.String("say", "", "")
	change := fs.String("change", "", "")
	var when, then []map[string]any
	fs.Func("if", "", func(v string) error { c, err := ruleCondition(v); when = append(when, c); return err })
	fs.Func("do", "", func(v string) error { a, err := ruleAction(v); then = append(then, a); return err })
	pauseRule := fs.String("pause", "", "")
	resumeRule := fs.String("resume", "", "")
	rm := fs.String("rm", "", "")
	endMute := fs.String("end", "", "")
	addPin := fs.String("pin", "", "")
	suggestions := fs.Bool("suggestions", false, "")
	dismiss := fs.String("dismiss", "", "")
	follow := fs.String("follow", "", "")
	use := fs.String("use", "", "")
	markdown := fs.Bool("markdown", false, "")
	outFile := fs.String("o", "", "")
	into := fs.String("into", "", "")
	mailAddress := fs.String("address", "", "")
	check := fs.Bool("check", false, "")
	themeFile := fs.String("file", "", "")
	folders := fs.String("folders", "", "")
	five := fs.String("five", "", "")
	suggest := fs.String("suggest", "", "")
	fiveFirst := fs.String("five-first", "", "")
	readAtEnd := fs.String("read-at-end", "", "")
	newsOnce := fs.String("news-once", "", "")
	welcomeBack := fs.String("welcome-back", "", "")
	advance := fs.String("advance", "", "")
	readOnNext := fs.String("read-on-next", "", "")
	var keys []string
	fs.Func("key", "", func(v string) error { keys = append(keys, v); return nil })
	arrange := fs.Bool("arrange", false, "")
	saidFile := fs.String("transcript", "", "")
	mcp := fs.Bool("mcp", false, "")
	nameKind := fs.String("kind", "", "")
	var ofName naming
	fs.StringVar(&ofName.kind, "is", "", "")
	fs.Int64Var(&ofName.same, "same", 0, "")
	fs.BoolVar(&ofName.apart, "apart", false, "")
	fs.BoolVar(&ofName.hides, "hide", false, "")
	fs.BoolVar(&ofName.shows, "unhide", false, "")
	period := fs.String("period", "30", "")
	prices := fs.Bool("prices", false, "")
	var whole *bool
	fs.BoolFunc("whole", "", func(v string) error { b, err := strconv.ParseBool(v); whole = &b; return err })
	renew := fs.Bool("renew", false, "")
	stop := fs.Bool("stop", false, "")
	write := fs.Bool("write", false, "")
	makeIt := fs.Bool("make", false, "")
	remove := fs.Bool("remove", false, "")
	rename := fs.Bool("rename", false, "")
	merge := fs.Bool("merge", false, "")
	var hue *string
	fs.Func("hue", "", func(v string) error { hue = &v; return nil })
	first := fs.Bool("next", false, "")
	fill := fs.Int("fill", 0, "")
	clearAll := fs.Bool("clear", false, "")
	translate := fs.Bool("translate", false, "")
	question := fs.String("question", "", "")
	soonID := fs.String("soon", "", "")
	laterID := fs.String("later", "", "")
	neverID := fs.String("never", "", "")
	askID := fs.String("ask", "", "")
	otd := map[string]any{}
	fs.Func("moments", "", func(v string) error {
		list := []string{}
		for _, m := range strings.Split(v, ",") {
			if m = strings.TrimSpace(m); m != "" {
				list = append(list, m)
			}
		}
		otd["moments"] = list
		return nil
	})
	for _, name := range []string{"shape", "link", "project"} {
		fs.Func(name, "", func(v string) error { otd[name] = v; return nil })
	}
	for _, name := range []string{"back", "forth"} {
		fs.Func(name, "", func(v string) error { b, err := strconv.ParseBool(v); otd[name] = b; return err })
	}
	service := map[string]any{}
	fs.Func("what", "", func(v string) error { service["what"] = v; return nil })
	fs.BoolFunc("text", "", func(v string) error { b, err := strconv.ParseBool(v); service["text"] = b; return err })
	// Flags may come after the words, as people type them.
	var words []string
	for {
		if err := fs.Parse(args); err != nil {
			return fmt.Errorf("%w\n\n%s", err, usage)
		}
		if fs.NArg() == 0 {
			break
		}
		words = append(words, fs.Arg(0))
		args = fs.Args()[1:]
	}

	if cmd == "skill" {
		name, body := skills.CLIName, skills.CLI
		if *mcp {
			name, body = skills.MCPName, skills.MCP
		}
		if *asJSON {
			raw, _ := json.MarshalIndent(map[string]string{"name": name, "content": body}, "", "  ")
			_, err := fmt.Fprintf(out, "%s\n", raw)
			return err
		}
		_, err := fmt.Fprint(out, body)
		return err
	}

	if cmd == "login" {
		if len(words) != 2 {
			return errors.New("otr login URL TOKEN")
		}
		u, err := url.Parse(words[0])
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return errors.New("the URL is the address of the server, such as https://read.example.com")
		}
		c := &client{config{URL: u.Scheme + "://" + u.Host, Token: words[1]}, &http.Client{Timeout: 30 * time.Second}}
		var st struct{ Me *struct{ Name, Email string } }
		if err := c.call(ctx, "GET", "/api/v1/status", nil, &st); err != nil {
			return err
		}
		if st.Me == nil {
			return errors.New("the server does not know this token")
		}
		p, err := configPath()
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			return err
		}
		raw, _ := json.MarshalIndent(c.config, "", "  ")
		if err := os.WriteFile(p, raw, 0o600); err != nil {
			return err
		}
		fmt.Fprintf(out, "Signed in as %s <%s>. Saved in %s.\n", st.Me.Name, st.Me.Email, p)
		return nil
	}

	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	c := &client{cfg, &http.Client{Timeout: 5 * time.Minute}}
	raw := func(method, path string, body any) error {
		var r json.RawMessage
		if err := c.call(ctx, method, path, body, &r); err != nil {
			return err
		}
		var pretty bytes.Buffer
		if json.Indent(&pretty, r, "", "  ") != nil {
			_, err := out.Write(r)
			return err
		}
		_, err := fmt.Fprintln(out, pretty.String())
		return err
	}
	ids := func() ([]int64, error) {
		if len(words) == 0 {
			return nil, errors.New("give one or more article ids")
		}
		var list []int64
		for _, w := range words {
			id, err := strconv.ParseInt(w, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("%q is not an article id", w)
			}
			list = append(list, id)
		}
		return list, nil
	}

	// withLogin is the name given with -login and its password, for a request about a source; nil without -login.
	withLogin := func() (map[string]string, error) {
		if login == nil {
			return nil, nil
		}
		password, err := readPassword(*login)
		return map[string]string{"name": *login, "password": password}, err
	}

	switch cmd {
	case "whoami":
		var st struct {
			Me *struct{ Name, Email string }
			AI bool
		}
		if *asJSON {
			return raw("GET", "/api/v1/status", nil)
		}
		if err := c.call(ctx, "GET", "/api/v1/status", nil, &st); err != nil {
			return err
		}
		fmt.Fprintf(out, "%s <%s>, on %s\n", st.Me.Name, st.Me.Email, c.URL)
		return nil
	case "theme":
		return theme(ctx, c, words, *themeFile, *rm, map[string]string{"sidebarFolders": *folders, "fiveAtATime": *five, "suggestions": *suggest, "readAtEnd": *readAtEnd, "fiveFirst": *fiveFirst, "newsOnce": *newsOnce, "welcomeBack": *welcomeBack, "advance": *advance, "readOnNext": *readOnNext}, keys, *asJSON, out)
	case "sources":
		if *mend {
			return mendSources(ctx, c, words, *asJSON, out)
		}
		if *tidy {
			return tidySources(ctx, c, *all, *asJSON, out)
		}
		path, body := "/api/v1/sources", any(nil)
		if *arrange {
			if err := c.call(ctx, "PUT", path+"/order", map[string]any{"folders": arrangement(words)}, nil); err != nil {
				return err
			}
			words = nil
		}
		if folder != nil || every != nil || weight != nil || pages != nil || textService != nil || proxy != nil || notify != nil || archive != nil || *unfollow {
			if len(words) == 0 {
				return errors.New("otr sources ID… -folder NAME | -every MIN | -weight N | -pages opened|always|never | -text-service URL|off | -proxy on|off | -notify on|off | -archive on|off | -unfollow")
			}
			change := map[string]any{"ids": words, "folder": folder, "every": every, "weight": weight, "unfollow": *unfollow}
			if pages != nil {
				change["pages"] = pages
			}
			if textService != nil {
				change["textService"] = textService
			}
			if proxy != nil {
				change["proxy"] = proxy
			}
			if notify != nil {
				change["notify"] = notify
			}
			if archive != nil {
				change["archive"] = archive
			}
			path, body = "/api/v1/sources/bulk", change
		}
		method := "GET"
		if body != nil {
			method = "POST"
		}
		if login != nil || *noLogin {
			if len(words) != 1 || body != nil || login != nil && *noLogin {
				return errors.New("otr sources ID -login NAME | -no-login")
			}
			path, method = "/api/v1/sources/"+url.PathEscape(words[0])+"/login", "DELETE"
			if login != nil {
				given, err := withLogin()
				if err != nil {
					return err
				}
				method, body = "PUT", given
			}
		}
		if *asJSON {
			return raw(method, path, body)
		}
		var r struct {
			Sources []struct {
				ID, Name, Folder, Care, Error string
				Weeks                         []int
				Articles30, Opened30, Weight  int
			}
			Care struct {
				All, Folders int
				Groups       map[string]int
				Week         struct{ Articles, Opened, Few int }
			}
		}
		if err := c.call(ctx, method, path, body, &r); err != nil {
			return err
		}
		fmt.Fprintf(out, "%d sources in %d folders. Last week: %d articles, %d opened, 80%% of them from %d sources.\n",
			r.Care.All, r.Care.Folders, r.Care.Week.Articles, r.Care.Week.Opened, r.Care.Week.Few)
		fmt.Fprintf(out, "broken %d · quiet %d · never opened %d · noisy %d · loved %d\n\n",
			r.Care.Groups["broken"], r.Care.Groups["quiet"], r.Care.Groups["never"], r.Care.Groups["noisy"], r.Care.Groups["loved"])
		t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
		fmt.Fprintln(t, "ID\tCARE\tWEEK\tOPENED 30D\tWEIGHT\tNAME\tFOLDER")
		for _, s := range r.Sources {
			if *care != "" && s.Care != *care {
				continue
			}
			week := 0
			if len(s.Weeks) > 0 {
				week = s.Weeks[len(s.Weeks)-1]
			}
			c := s.Care
			if c == "" {
				c = "-"
			}
			fmt.Fprintf(t, "%s\t%s\t%d\t%d/%d\t%+d\t%s\t%s\n", s.ID, c, week, s.Opened30, s.Articles30, s.Weight, s.Name, s.Folder)
		}
		return t.Flush()
	case "starters":
		return starters(ctx, c, words, *inLanguage, *all, *asJSON, out)
	case "preview":
		if len(words) > 1 || *themeFile != "" && len(words) == 0 {
			return many(ctx, c, words, *themeFile, folder, false, *asJSON, out)
		}
		if len(words) != 1 {
			return errors.New("otr preview URL [-list PATH] [-watch page] [-words TEXT] [-login NAME] | URL… | -file FILE")
		}
		body := map[string]any{"url": words[0]}
		if given, err := withLogin(); err != nil {
			return err
		} else if given != nil {
			body["login"] = given
		}
		if *part != "" {
			body["list"] = *part
		}
		if *watchPart != "" {
			body["watch"] = *watchPart
		}
		if *piece != "" {
			body["words"] = *piece
		}
		if *asJSON {
			return raw("POST", "/api/v1/sources/preview", body)
		}
		if *watchPart != "" || *piece != "" {
			return previewWatched(ctx, c, body, out)
		}
		var r struct {
			Preview struct {
				URL, Title, SiteURL, Description, Folder string
				Following                                bool
				PerDay                                   float64
				Minutes                                  int
				Articles                                 []struct{ Title, Published string }
				Alike                                    []string
				Cites                                    []struct {
					Site  string
					Times int
				}
				List  string
				Lists []struct {
					List     string
					Count    int
					Articles []struct{ Title string }
				}
			}
		}
		if err := c.call(ctx, "POST", "/api/v1/sources/preview", body, &r); err != nil {
			return err
		}
		p := r.Preview
		fmt.Fprintf(out, "%s\n%s\n", p.Title, p.URL)
		if p.Description != "" {
			fmt.Fprintf(out, "%s\n", p.Description)
		}
		if p.List == "" {
			fmt.Fprintf(out, "\nAbout %.1f articles a day, %d min each.\n", p.PerDay, p.Minutes)
		} else {
			fmt.Fprint(out, "\nThis page has no feed. Read can follow the articles it lists:\n")
		}
		for _, a := range p.Articles {
			fmt.Fprintf(out, "  %s  %s\n", strings.SplitN(a.Published, "T", 2)[0], a.Title)
		}
		if p.Folder != "" {
			fmt.Fprintf(out, "\nFits in %s, with %s.\n", p.Folder, strings.Join(p.Alike, ", "))
		}
		if len(p.Cites) > 0 {
			var sites []string
			for _, c := range p.Cites {
				sites = append(sites, c.Site)
			}
			fmt.Fprintf(out, "Cites often: %s\n", strings.Join(sites, ", "))
		}
		if len(p.Lists) > 1 {
			fmt.Fprintln(out, "\nOther parts of the page, if these are not its articles:")
			for _, l := range p.Lists {
				if l.List != p.List && len(l.Articles) > 0 {
					fmt.Fprintf(out, "  -list %s  (%d, such as %s)\n", shellWord(l.List), l.Count, l.Articles[0].Title)
				}
			}
		}
		with := ""
		if login != nil {
			with = " -login " + shellWord(*login)
		}
		if p.Following {
			fmt.Fprintln(out, "You follow it already.")
		} else if p.List != "" {
			fmt.Fprintf(out, "\nFollow it with: otr add %s -list %s%s\n", shellWord(p.URL), shellWord(p.List), with)
		} else {
			fmt.Fprintf(out, "Follow it with: otr add %s%s\n", p.URL, with)
		}
		return nil
	case "list":
		q := url.Values{"show": {"unread"}}
		if *all || len(words) > 0 {
			q.Set("show", "all")
		}
		if *show != "" {
			q.Set("show", *show)
		}
		if folder != nil {
			q.Set("folder", *folder)
		}
		if *order != "" {
			q.Set("order", *order)
		}
		if *remember {
			if *order == "" && *show == "" || (*source == "") == (folder == nil) {
				return errors.New("otr list -source ID | -folder NAME [-order oldest|newest] [-show unread|all|read] -remember")
			}
			in := map[string]string{"source": *source, "folder": q.Get("folder"), "order": *order, "show": *show}
			if err := c.call(ctx, "PUT", "/api/v1/items/order", in, nil); err != nil {
				return err
			}
		}
		if *source != "" {
			q.Set("source", *source)
		}
		if *label != "" {
			q.Set("label", *label)
		}
		if len(words) > 0 {
			q.Set("q", strings.Join(words, " "))
		}
		if z := zone(); z != "" && (*month != "" || *months) {
			q.Set("timezone", z)
		}
		if *months {
			return c.months(ctx, out, q, *asJSON)
		}
		if *month != "" {
			q.Set("month", *month)
		}
		path := "/api/v1/items?" + q.Encode()
		if *asJSON {
			return raw("GET", path, nil)
		}
		var r struct{ Items []article }
		if err := c.call(ctx, "GET", path, nil, &r); err != nil {
			return err
		}
		t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
		for i, a := range r.Items {
			if i == *n {
				break
			}
			mark := " "
			switch {
			case a.Kept > 0:
				mark = "*"
			case !a.Read:
				mark = "•"
			}
			if *show != "" { // the lists of the library say where each article is, and since when
				day := ""
				if at, err := time.Parse(time.RFC3339, a.Touched); err == nil {
					day = at.Local().Format("Mon 2 Jan")
				}
				mark += "\t" + a.State + "\t" + day
			}
			more := ""
			if n := len(a.Versions); n > 0 { // the same news elsewhere; -json has them all
				more = fmt.Sprintf(" (+%d)", n)
			}
			fmt.Fprintf(t, "%d\t%s\t%s\t%s%s\n", a.ID, mark, a.Source, a.Title, more)
		}
		return t.Flush()
	case "read":
		list, err := ids()
		if err != nil {
			return err
		}
		path, method := fmt.Sprintf("/api/v1/items/%d", list[0]), "GET"
		if *outFile != "" {
			n, err := c.download(ctx, path+"/file", *outFile)
			if err != nil {
				return err
			}
			fmt.Fprintf(out, "%s (%d bytes)\n", *outFile, n)
			return nil
		}
		if *placeAt >= 0 {
			if err := c.call(ctx, "PATCH", path, map[string]int{"place": *placeAt}, nil); err != nil {
				return err
			}
			if !*asJSON {
				fmt.Fprintln(out, "1 done.")
			}
			return nil
		}
		if *edits {
			if *asJSON {
				return raw("GET", path+"/changes", nil)
			}
			return c.changes(ctx, out, path+"/changes")
		}
		switch {
		case *fromPage && *fromFeed:
			return errors.New("otr read ID -page or -feed, not both")
		case *fromPage:
			path, method = path+"/page", "POST"
		case *fromFeed:
			path, method = path+"/page", "DELETE"
		}
		if *asJSON {
			return raw(method, path, nil)
		}
		var r struct{ Item article }
		if err := c.call(ctx, method, path, nil, &r); err != nil {
			return err
		}
		if r.Item.Page == "wanted" { // the feed cut it: the rest is on its page, when that can be read
			var whole struct{ Item article }
			if err := c.call(ctx, "POST", path+"/page", nil, &whole); err == nil {
				r = whole
			}
		}
		a := r.Item
		meta := a.Source
		if a.Author != "" {
			meta += " · " + a.Author
		}
		if when, err := time.Parse(time.RFC3339, a.Published); err == nil {
			meta += " · " + when.Format("2 January 2006")
		}
		text := content.Text(a.Content, content.MaxText)
		if text == "" {
			text = a.Summary
		}
		if *goOn {
			text = fromPlace(text, a.Place)
		}
		if when, err := time.Parse(time.RFC3339, a.Edited); err == nil {
			meta += " · edited " + when.Local().Format("2 January 2006")
		}
		if a.Paid {
			meta += " · behind a paywall"
		}
		fmt.Fprintf(out, "%s\n%s\n%s\n\n%s\n", a.Title, meta, a.URL, text)
		return nil
	case "save": // up to 0.3, apart from the memory
		return errors.New("saving is keeping in the memory now: otr keep ID… keeps, otr memory lists")
	case "mark":
		list, err := ids()
		if err != nil {
			return err
		}
		change := map[string]any{"read": !*unread}
		if *state != "" {
			change = map[string]any{"state": *state}
		}
		for _, id := range list {
			if err := c.call(ctx, "PATCH", fmt.Sprintf("/api/v1/items/%d", id), change, nil); err != nil {
				return fmt.Errorf("%d: %w", id, err)
			}
		}
		if !*asJSON {
			fmt.Fprintf(out, "%d done.\n", len(list))
		}
		return nil
	case "change":
		return changeMany(ctx, c, words, manyFlags{source: *source, folder: folder, label: *label, show: *show, category: *category, until: until, except: except, preview: *preview}, *asJSON, out)
	case "tidy":
		return tidyUp(ctx, c, words, *asJSON, raw, out)
	case "later":
		if len(words) == 0 {
			path := "/api/v1/items?show=later"
			if *asJSON {
				return raw("GET", path, nil)
			}
			var r struct {
				Items []struct {
					article
					Later string `json:"later"`
				}
			}
			if err := c.call(ctx, "GET", path, nil, &r); err != nil {
				return err
			}
			if len(r.Items) == 0 {
				fmt.Fprintln(out, "Nothing put off.")
				return nil
			}
			t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
			for i, a := range r.Items {
				if i == *n {
					break
				}
				when := "someday"
				if at, err := time.Parse(time.RFC3339, a.Later); err == nil {
					when = at.Local().Format("Mon 2 Jan 15:04")
				}
				fmt.Fprintf(t, "%d\t%s\t%s\t%s\n", a.ID, when, a.Source, a.Title)
			}
			return t.Flush()
		}
		for i, w := range words {
			if !strings.Contains(w, ".") {
				continue
			}
			var r struct {
				Item article `json:"item"`
			}
			if at, err := os.Stat(w); err == nil && at.Mode().IsRegular() { // #nosec G703 -- the person names the file on their own command line
				if err := c.upload(ctx, "/api/v1/files?name="+url.QueryEscape(filepath.Base(w)), []string{w}, &r); err != nil {
					return fmt.Errorf("%s: %w", w, err)
				}
				fmt.Fprintf(out, "%d\t%s\n", r.Item.ID, r.Item.Title)
				words[i] = strconv.FormatInt(r.Item.ID, 10)
				continue
			}
			in := map[string]string{"url": w}
			if *themeFile != "" {
				page, err := os.ReadFile(*themeFile) // #nosec G304 G703 -- the person names the file on their own command line
				if err != nil {
					return err
				}
				in["html"] = string(page)
			}
			if *saidFile != "" {
				said, err := os.ReadFile(*saidFile) // #nosec G304 G703 -- the person names the file on their own command line
				if err != nil {
					return err
				}
				in["transcript"] = string(said)
			}
			if err := c.call(ctx, "POST", "/api/v1/saved", in, &r); err != nil {
				return fmt.Errorf("%s: %w", w, err)
			}
			fmt.Fprintf(out, "%d\t%s\n", r.Item.ID, r.Item.Title)
			words[i] = strconv.FormatInt(r.Item.ID, 10)
		}
		list, err := ids()
		if err != nil {
			return err
		}
		when := "someday"
		if until != nil {
			if when, err = laterUntil(*until, time.Now()); err != nil {
				return err
			}
		}
		for _, id := range list {
			if err := c.call(ctx, "PATCH", fmt.Sprintf("/api/v1/items/%d", id), map[string]string{"later": when}, nil); err != nil {
				return fmt.Errorf("%d: %w", id, err)
			}
		}
		if !*asJSON {
			switch when {
			case "":
				fmt.Fprintf(out, "%d back in the unread.\n", len(list))
			case "someday":
				fmt.Fprintf(out, "%d put off until you have time.\n", len(list))
			default:
				at, _ := time.Parse(time.RFC3339, when)
				fmt.Fprintf(out, "%d put off until %s.\n", len(list), at.Local().Format("Mon 2 Jan 15:04"))
			}
		}
		return nil
	case "sound":
		list, err := ids()
		if err != nil {
			return err
		}
		if len(list) != 1 || *makeIt && *remove {
			return errors.New("otr sound ID [-make | -remove]")
		}
		path, method := fmt.Sprintf("/api/v1/items/%d/sound", list[0]), "GET"
		if *remove {
			if err := c.call(ctx, "DELETE", path, nil, nil); err != nil {
				return err
			}
		} else if *makeIt {
			method = "POST"
		}
		if *asJSON {
			return raw(method, path, nil)
		}
		return spoken(ctx, c, out, method, path, list[0])
	case "transcript":
		list, err := ids()
		if err != nil {
			return err
		}
		if len(list) != 1 || *write && *stop {
			return errors.New("otr transcript ID [-write | -stop]")
		}
		path, method := fmt.Sprintf("/api/v1/items/%d/transcript", list[0]), "GET"
		if *stop {
			if err := c.call(ctx, "DELETE", path, nil, nil); err != nil {
				return err
			}
		} else if *write {
			method = "POST"
		}
		if *asJSON {
			return raw(method, path, nil)
		}
		return written(ctx, c, out, method, path, list[0])
	case "halfway":
		if *asJSON {
			return raw("GET", "/api/v1/halfway", nil)
		}
		var r struct {
			Items []struct {
				article
				Position, Duration int
			}
		}
		if err := c.call(ctx, "GET", "/api/v1/halfway", nil, &r); err != nil {
			return err
		}
		if len(r.Items) == 0 {
			fmt.Fprintln(out, "Nothing left halfway.")
			return nil
		}
		t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
		for _, a := range r.Items {
			how := "half read"
			if a.Position > 0 {
				how = "heard to " + clock(a.Position)
			}
			fmt.Fprintf(t, "%d\t%s\t%s\t%s\n", a.ID, how, a.Source, a.Title)
		}
		return t.Flush()
	case "sitting":
		return sitting(ctx, c, words, sittingFor{*forWhat, *speed, *voice, *asJSON}, out)
	case "queue":
		type step struct {
			method, path string
			body         any
		}
		steps := []step{{"GET", "/api/v1/queue", nil}}
		switch {
		case *clearAll && len(words) == 0:
			steps[0] = step{"PUT", "/api/v1/queue", map[string]any{"ids": []int64{}}}
		case *fill > 0 && len(words) == 0:
			steps[0] = step{"POST", "/api/v1/queue/fill", map[string]int{"minutes": *fill}}
		case len(words) > 0:
			list, err := ids()
			if err != nil {
				return err
			}
			if *remove {
				steps = nil
				for _, id := range list {
					steps = append(steps, step{"DELETE", fmt.Sprintf("/api/v1/queue/%d", id), nil})
				}
				break
			}
			body := map[string]any{"ids": list}
			if *first {
				body["after"] = 0
			}
			steps[0] = step{"POST", "/api/v1/queue", body}
		case *remove || *first || *clearAll:
			return errors.New("otr queue ID… [-next | -remove], or otr queue -fill MINUTES, -clear")
		}
		var answer json.RawMessage
		for _, s := range steps {
			if err := c.call(ctx, s.method, s.path, s.body, &answer); err != nil {
				return err
			}
		}
		if *asJSON {
			fmt.Fprintln(out, string(answer))
			return nil
		}
		var r struct {
			Items []struct {
				article
				Position, Duration int
			}
		}
		if err := json.Unmarshal(answer, &r); err != nil {
			return err
		}
		if len(r.Items) == 0 {
			fmt.Fprintln(out, "Nothing is lined up.")
			return nil
		}
		t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
		for _, a := range r.Items {
			long := ""
			if a.Duration > 0 {
				long = clock(a.Duration - a.Position)
			}
			fmt.Fprintf(t, "%d\t%s\t%s\t%s\n", a.ID, long, a.Source, a.Title)
		}
		return t.Flush()
	case "explore":
		if *asJSON {
			return raw("GET", "/api/v1/explore", nil)
		}
		var r struct {
			Unusual *article
			Shelves []struct {
				Folder string
				Items  []article
			}
		}
		if err := c.call(ctx, "GET", "/api/v1/explore", nil, &r); err != nil {
			return err
		}
		if r.Unusual == nil && len(r.Shelves) == 0 {
			fmt.Fprintln(out, "Nothing unread.")
			return nil
		}
		show := func(title string, list ...article) {
			fmt.Fprintln(out, title)
			for _, a := range list {
				fmt.Fprintf(out, "  %d  %s · %s\n", a.ID, a.Title, a.Source)
			}
			fmt.Fprintln(out)
		}
		if r.Unusual != nil {
			show("Out of the ordinary", *r.Unusual)
		}
		for _, sh := range r.Shelves {
			show(cmp.Or(sh.Folder, "In no folder"), sh.Items...)
		}
		return nil
	case "pins":
		type pin struct {
			Kind string `json:"kind"`
			Ref  string `json:"ref"`
			Name string `json:"name,omitempty"`
		}
		var r struct{ Pins []pin }
		if *addPin == "" && *rm == "" && *asJSON {
			return raw("GET", "/api/v1/pins", nil)
		}
		if err := c.call(ctx, "GET", "/api/v1/pins", nil, &r); err != nil {
			return err
		}
		if one := cmp.Or(*addPin, *rm); one != "" {
			kind, ref, ok := strings.Cut(one, ":")
			if !ok {
				return errors.New("otr pins -pin KIND:NAME, as folder:Home")
			}
			pins := slices.DeleteFunc(r.Pins, func(p pin) bool { return p.Kind == kind && p.Ref == ref })
			if *addPin != "" {
				pins = append(pins, pin{Kind: kind, Ref: ref})
			}
			body := map[string]any{"pins": pins}
			if *asJSON {
				return raw("PUT", "/api/v1/pins", body)
			}
			if err := c.call(ctx, "PUT", "/api/v1/pins", body, &r); err != nil {
				return err
			}
		}
		t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
		for _, p := range r.Pins {
			fmt.Fprintf(t, "%s:%s\t%s\n", p.Kind, p.Ref, p.Name)
		}
		return t.Flush()
	case "listen":
		if len(words) == 0 {
			path := "/api/v1/items?show=listening"
			if *unread {
				path = "/api/v1/items?show=episodes"
			}
			if *asJSON {
				return raw("GET", path, nil)
			}
			return listening(ctx, c, out, path, *n)
		}
		list, err := ids()
		if err != nil {
			return err
		}
		if len(list) != 1 || (*at == "") == !*done {
			return errors.New("otr listen ID -at 31:20, or -done")
		}
		state := map[string]any{"finished": true}
		if !*done {
			secs, err := secondsOf(*at)
			if err != nil {
				return err
			}
			state = map[string]any{"position": secs}
		}
		if err := c.call(ctx, "PATCH", fmt.Sprintf("/api/v1/items/%d", list[0]), state, nil); err != nil {
			return err
		}
		if !*asJSON {
			fmt.Fprintln(out, "1 done.")
		}
		return nil
	case "label":
		if len(words) < 2 {
			return errors.New("otr label NAME ID… [-undo]")
		}
		name := words[0]
		words = words[1:]
		list, err := ids()
		if err != nil {
			return err
		}
		method := "PUT"
		if *undo {
			method = "DELETE"
		}
		for _, id := range list {
			if err := c.call(ctx, method, fmt.Sprintf("/api/v1/items/%d/labels/%s", id, url.PathEscape(name)), nil, nil); err != nil {
				return fmt.Errorf("%d: %w", id, err)
			}
		}
		if !*asJSON {
			fmt.Fprintf(out, "%d done.\n", len(list))
		}
		return nil
	case "labels":
		if sh := (shaping{*makeIt, *arrange, *rename, *merge, *remove, hue}); sh.any() {
			if !*asJSON {
				return shapeLabels(ctx, c, words, sh, nil, out)
			}
			return shapeLabels(ctx, c, words, sh, raw, out)
		}
		if *keepName != "" {
			if err := c.call(ctx, "POST", "/api/v1/labels/"+url.PathEscape(*keepName)+"/keep", nil, nil); err != nil {
				return err
			}
			if !*asJSON {
				fmt.Fprintf(out, "%s is yours.\n", *keepName)
			}
			return nil
		}
		if *asJSON {
			return raw("GET", "/api/v1/labels", nil)
		}
		var r struct {
			Labels []struct {
				Label     string
				Unread    int
				Temporary bool
				Shared    bool
			}
		}
		if err := c.call(ctx, "GET", "/api/v1/labels", nil, &r); err != nil {
			return err
		}
		t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
		for _, l := range r.Labels {
			note := ""
			if l.Temporary {
				note = "temporary, by the AI"
			}
			if l.Shared {
				note = "shared (otr share)"
			}
			fmt.Fprintf(t, "%s\t%d unread\t%s\n", l.Label, l.Unread, note)
		}
		return t.Flush()
	case "share":
		if *keptID != 0 {
			if len(words) > 0 {
				return errors.New("otr share -kept ID [-renew] [-stop]")
			}
			return sharePage(ctx, c, *keptID, *renew, *stop, *asJSON, out)
		}
		return share(ctx, c, words, whole, *renew, *stop, *asJSON, out)
	case "collect":
		list, err := ids()
		if err != nil {
			return err
		}
		for _, id := range list {
			path := fmt.Sprintf("/api/v1/items/%d/ai-labels", id)
			method := "POST"
			if *undo {
				method = "DELETE"
			}
			if *asJSON {
				if err := raw(method, path, nil); err != nil {
					return fmt.Errorf("%d: %w", id, err)
				}
				continue
			}
			var r struct {
				Removed  int
				AILabels []struct {
					Label     string
					Temporary bool
				}
			}
			if err := c.call(ctx, method, path, nil, &r); err != nil {
				return fmt.Errorf("%d: %w", id, err)
			}
			if *undo {
				fmt.Fprintf(out, "%d  %d taken off\n", id, r.Removed)
				continue
			}
			names := make([]string, len(r.AILabels))
			for i, l := range r.AILabels {
				names[i] = l.Label
				if l.Temporary {
					names[i] += " (temporary)"
				}
			}
			fmt.Fprintf(out, "%d  %s\n", id, cmp.Or(strings.Join(names, ", "), "no label fits"))
		}
		return nil
	case "translate":
		list, err := ids()
		if err != nil {
			return err
		}
		path, body := fmt.Sprintf("/api/v1/items/%d/translation", list[0]), map[string]string{"lang": cmp.Or(*inLanguage, language())}
		for {
			var r struct {
				Translation struct {
					Title, Content, By string
					Translated, Total  int
				}
			}
			var answer json.RawMessage
			if err := c.call(ctx, "POST", path, body, &answer); err != nil {
				return err
			}
			if err := json.Unmarshal(answer, &r); err != nil {
				return err
			}
			t := r.Translation
			if t.Translated < t.Total {
				fmt.Fprintf(os.Stderr, "%d%%\n", 100*t.Translated/t.Total)
				continue
			}
			if *asJSON {
				fmt.Fprintln(out, string(answer))
				return nil
			}
			fmt.Fprintf(out, "%s\n%s\n\n%s\n", t.Title, t.By, content.Text(t.Content, content.MaxText))
			return nil
		}
	case "explain":
		const how = "otr explain ID WORDS… [-translate | -question TEXT] (or -kept ID WORDS…)"
		body := map[string]any{"lang": language(), "do": "explain"}
		if *keptID != 0 {
			body["kept"] = *keptID
		} else {
			if len(words) < 2 {
				return errors.New(how)
			}
			id, err := strconv.ParseInt(words[0], 10, 64)
			if err != nil {
				return errors.New(how)
			}
			body["item"], words = id, words[1:]
		}
		if body["quote"] = strings.Join(words, " "); body["quote"] == "" {
			return errors.New(how)
		}
		if *translate {
			body["do"], body["lang"] = "translate", cmp.Or(*inLanguage, language())
		} else if *question != "" {
			body["do"], body["question"] = "ask", *question
		}
		if *asJSON {
			return raw("POST", "/api/v1/passage", body)
		}
		var r struct{ Text string }
		if err := c.call(ctx, "POST", "/api/v1/passage", body, &r); err != nil {
			return err
		}
		fmt.Fprintln(out, r.Text)
		return nil
	case "summary":
		if len(words) == 0 || prompt != nil {
			if len(words) > 0 {
				return errors.New("otr summary -prompt takes no article: it changes every summary")
			}
			method, body := "GET", any(nil)
			if prompt != nil {
				method, body = "PUT", map[string]string{"prompt": *prompt}
			}
			if *asJSON {
				return raw(method, "/api/v1/summary/prompt", body)
			}
			var r struct{ Prompt string }
			if err := c.call(ctx, method, "/api/v1/summary/prompt", body, &r); err != nil {
				return err
			}
			fmt.Fprintln(out, r.Prompt)
			return nil
		}
		list, err := ids()
		if err != nil {
			return err
		}
		path := fmt.Sprintf("/api/v1/items/%d/summary", list[0])
		body := map[string]any{"lang": language()}
		if *inLanguage != "" {
			body["language"] = *inLanguage
		}
		if *again {
			body["refresh"] = true
		}
		if *asJSON {
			return raw("POST", path, body)
		}
		var r struct{ Summary string }
		if err := c.call(ctx, "POST", path, body, &r); err != nil {
			return err
		}
		fmt.Fprintln(out, r.Summary)
		return nil
	case "wait":
		method, body := "GET", any(nil)
		if len(words) > 0 {
			n, err := strconv.Atoi(words[0])
			if err != nil || len(words) > 1 {
				return errors.New("otr wait [MINUTES]")
			}
			method, body = "PUT", map[string]int{"minutes": n}
		}
		if *asJSON {
			return raw(method, "/api/v1/ai/wait", body)
		}
		var r struct{ Minutes int }
		if err := c.call(ctx, method, "/api/v1/ai/wait", body, &r); err != nil {
			return err
		}
		fmt.Fprintf(out, "Read waits up to %d minutes for the AI.\n", r.Minutes)
		return nil
	case "backups", "backup":
		if len(words) > 0 {
			return errors.New("otr " + cmd + " takes no words")
		}
		method := "GET"
		if cmd == "backup" {
			method = "POST"
		}
		if *asJSON {
			return raw(method, "/api/v1/backups", nil)
		}
		type info struct {
			Name      string    `json:"name"`
			Size      int64     `json:"size"`
			CreatedAt time.Time `json:"createdAt"`
		}
		show := func(b info) string {
			return fmt.Sprintf("%s  %s  %.1f MB", b.CreatedAt.Local().Format("2006-01-02 15:04"), b.Name, float64(b.Size)/(1<<20))
		}
		if cmd == "backup" {
			var r struct{ Backup info }
			if err := c.call(ctx, method, "/api/v1/backups", nil, &r); err != nil {
				return err
			}
			fmt.Fprintln(out, "Made "+show(r.Backup))
			return nil
		}
		var r struct {
			Backups []info
			Keep    int
			Folder  string
		}
		if err := c.call(ctx, method, "/api/v1/backups", nil, &r); err != nil {
			return err
		}
		if r.Keep == 0 {
			fmt.Fprintln(out, "The daily backup is off (OTR_BACKUPS=0).")
		} else {
			fmt.Fprintf(out, "One a day, the newest %d kept, in %s on the server.\n", r.Keep, r.Folder)
		}
		for _, b := range r.Backups {
			fmt.Fprintln(out, show(b))
		}
		return nil
	case "atlas":
		var print func(method, path string, body any) error
		if *asJSON {
			print = raw
		}
		return atlas(ctx, c, words, *nameKind, ofName, print, out)
	case "galaxy":
		if len(words) > 1 {
			return errors.New("otr galaxy takes at most the number of a theme")
		}
		if *bySource {
			if len(words) > 0 || *label != "" {
				return errors.New("otr galaxy -sources takes nothing else")
			}
			if *asJSON {
				return raw("GET", "/api/v1/galaxy/sources", nil)
			}
			return showWorlds(ctx, c, out)
		}
		if *label != "" {
			path := "/api/v1/galaxy/close?collection=" + url.QueryEscape(*label)
			if *asJSON {
				return raw("GET", path, nil)
			}
			return showClose(ctx, c, path, out)
		}
		path := "/api/v1/galaxy/themes"
		if len(words) == 1 {
			if _, err := strconv.Atoi(words[0]); err != nil {
				return fmt.Errorf("a theme is its number in otr galaxy, not %q", words[0])
			}
			path += "/" + words[0]
		}
		if *asJSON {
			return raw("GET", path, nil)
		}
		if len(words) == 1 {
			return showTheme(ctx, c, path, out)
		}
		return showThemes(ctx, c, path, out)
	case "stats":
		if *prices {
			list, err := pricesOf(words)
			if err != nil {
				return err
			}
			body := map[string]any{"prices": list}
			if *asJSON {
				return raw("PUT", "/api/v1/stats/prices", body)
			}
			if err := c.call(ctx, "PUT", "/api/v1/stats/prices", body, nil); err != nil {
				return err
			}
			fmt.Fprintf(out, "Kept %d prices.\n", len(list))
			return nil
		}
		if len(words) > 0 {
			return errors.New("otr stats takes no words, unless with -prices")
		}
		if *asJSON {
			return raw("GET", statsPath(*period), nil)
		}
		return showStats(ctx, c, *period, out)
	case "health":
		if len(words) > 0 {
			return errors.New("otr health takes no words")
		}
		if *asJSON {
			return raw("GET", "/api/v1/health", nil)
		}
		return showHealth(ctx, c, out)
	case "fetch":
		path := "/api/v1/sources/refresh"
		if len(words) == 1 {
			path = "/api/v1/sources/" + url.PathEscape(words[0]) + "/refresh"
		} else if len(words) > 1 {
			return errors.New("otr fetch [SOURCE_ID]")
		}
		if *asJSON {
			return raw("POST", path, nil)
		}
		if err := c.call(ctx, "POST", path, nil, nil); err != nil {
			return err
		}
		fmt.Fprintln(out, "Fetched.")
		return nil
	case "rules":
		type rule struct {
			ID       string          `json:"id"`
			SourceID string          `json:"sourceId"`
			Field    string          `json:"field"`
			Words    []string        `json:"words"`
			Except   []string        `json:"except,omitempty"`
			Action   string          `json:"action"`
			Label    string          `json:"label,omitempty"`
			Hits     int             `json:"hits"`
			When     []ruleCond      `json:"when,omitempty"`
			Then     []ruleActionOut `json:"then,omitempty"`
			Paused   bool            `json:"paused,omitempty"`
			Waiting  int             `json:"waiting,omitempty"`
		}
		show := func(r rule) string {
			hits := fmt.Sprintf("%d caught", r.Hits)
			if r.Paused {
				hits += ", paused"
			}
			if r.Waiting > 0 {
				what := "for the AI to read"
				if looks(r.When) {
					what = "pages to look at"
				}
				hits += fmt.Sprintf(", %d %s", r.Waiting, what)
			}
			if len(r.Words) == 0 && len(r.When) > 0 {
				return fmt.Sprintf("%s\t%s\t→ %s\t%s", r.ID, sayConditions(r.When), sayActions(r.Then), hits)
			}
			what := r.Action
			if r.Action == "label" {
				what = "label " + r.Label
			}
			where := r.Field
			if r.SourceID != "" {
				where += " of " + r.SourceID
			}
			look := strings.Join(r.Words, ", ")
			if len(r.Except) > 0 {
				look += " but not " + strings.Join(r.Except, ", ")
			}
			return fmt.Sprintf("%s\t%s in %s\t→ %s\t%s", r.ID, look, where, what, hits)
		}
		switch {
		case *rm != "":
			if err := c.call(ctx, "DELETE", "/api/v1/rules/"+url.PathEscape(*rm), nil, nil); err != nil {
				return err
			}
			fmt.Fprintln(out, "Removed.")
			return nil
		case *dismiss != "":
			if err := c.call(ctx, "POST", "/api/v1/suggestions/dismiss", map[string]string{"key": *dismiss}, nil); err != nil {
				return err
			}
			fmt.Fprintln(out, "Dismissed.")
			return nil
		case *suggestions:
			if *asJSON {
				return raw("GET", "/api/v1/suggestions", nil)
			}
			var r struct {
				Suggestions []struct {
					Key, Source, Word string
					Skipped           int
				}
			}
			if err := c.call(ctx, "GET", "/api/v1/suggestions", nil, &r); err != nil {
				return err
			}
			if len(r.Suggestions) == 0 {
				fmt.Fprintln(out, "No suggestions.")
				return nil
			}
			t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
			for _, g := range r.Suggestions {
				fmt.Fprintf(t, "%s\t%q in %s: %d skipped without opening\n", g.Key, g.Word, g.Source, g.Skipped)
			}
			return t.Flush()
		case *pauseRule != "" || *resumeRule != "":
			id, paused, said := *pauseRule, true, "Paused."
			if id == "" {
				id, paused, said = *resumeRule, false, "It acts again, on what arrives from now on."
			}
			if err := c.call(ctx, "PATCH", "/api/v1/rules/"+url.PathEscape(id), map[string]bool{"paused": paused}, nil); err != nil {
				return err
			}
			fmt.Fprintln(out, said)
			return nil
		case *say != "":
			body := map[string]string{"text": *say}
			if *asJSON {
				return raw("POST", "/api/v1/rules/draft", body)
			}
			var d struct {
				Rule rule
				Left string
			}
			if err := c.call(ctx, "POST", "/api/v1/rules/draft", body, &d); err != nil {
				return err
			}
			fmt.Fprintf(out, "%s → %s\n", sayConditions(d.Rule.When), sayActions(d.Rule.Then))
			if d.Left != "" {
				fmt.Fprintf(out, "Not in the rule: %s\n", d.Left)
			}
			fmt.Fprintf(out, "Nothing is saved yet. To add it (or first see what it takes, with -preview):\n  otr rules%s\n", ruleArgs(d.Rule.When, d.Rule.Then))
			return nil
		case len(words) > 0 || len(when) > 0 || len(then) > 0:
			var body any = rule{SourceID: *source, Field: *field, Words: words, Except: except, Action: *action, Label: *label}
			switch {
			case len(when) == 0 && len(then) == 0:
				if *action == "" {
					return errors.New("a rule needs -action read, keep or label")
				}
			case len(words) > 0 || len(except) > 0 || *action != "" || *source != "" || *label != "":
				return errors.New("write a rule with -if and -do, or with words, -field and -action, not both")
			case len(when) == 0 || len(then) == 0 && !*preview:
				return errors.New("a rule needs an -if, such as -if title=crypto, and a -do, such as -do read")
			default:
				if len(then) == 0 {
					then = []map[string]any{{"do": "read"}} // a preview is only of what it takes
				}
				said := map[string]any{"when": when, "then": then}
				if *preview && slices.ContainsFunc(when, func(c map[string]any) bool { return c["field"] == "about" || c["field"] == "paid" }) {
					said["ask"] = true
				}
				body = said
			}
			method, path := "POST", "/api/v1/rules"
			switch {
			case *preview:
				path = "/api/v1/rules/preview"
			case *change != "":
				method, path = "PATCH", "/api/v1/rules/"+url.PathEscape(*change)
			}
			if *asJSON {
				return raw(method, path, body)
			}
			if *preview {
				var r struct {
					Matches, Total, Unread, Days, Asked, Unseen int
					Items                                       []article
				}
				if err := c.call(ctx, method, path, body, &r); err != nil {
					return err
				}
				if r.Asked > 0 {
					fmt.Fprintf(out, "Of the newest %d that meet the rest, the AI takes %d:\n", r.Asked, r.Matches)
				} else {
					fmt.Fprintf(out, "In the last %d days it would have caught %d articles of %d, %d of them unread:\n", r.Days, r.Matches, r.Total, r.Unread)
				}
				for _, a := range r.Items {
					fmt.Fprintf(out, "  %d  %s · %s\n", a.ID, a.Title, a.Source)
				}
				if r.Unseen > 0 {
					fmt.Fprintf(out, "%d more may be: their pages were not looked at yet. Again, Read looks at the newest 10.\n", r.Unseen)
				}
				return nil
			}
			var r struct {
				Rule    rule
				Applied int
			}
			if err := c.call(ctx, method, path, body, &r); err != nil {
				return err
			}
			if r.Rule.Waiting > 0 && looks(r.Rule.When) {
				fmt.Fprintf(out, "%s\nRead is looking at the pages of %d unread articles for it.\n", strings.ReplaceAll(show(r.Rule), "\t", "  "), r.Rule.Waiting)
				return nil
			}
			if r.Rule.Waiting > 0 {
				fmt.Fprintf(out, "%s\nThe AI is reading %d unread articles for it.\n", strings.ReplaceAll(show(r.Rule), "\t", "  "), r.Rule.Waiting)
				return nil
			}
			fmt.Fprintf(out, "%s\nIt acted on %d unread articles now.\n", strings.ReplaceAll(show(r.Rule), "\t", "  "), r.Applied)
			return nil
		}
		if *asJSON {
			return raw("GET", "/api/v1/rules", nil)
		}
		var r struct{ Rules []rule }
		if err := c.call(ctx, "GET", "/api/v1/rules", nil, &r); err != nil {
			return err
		}
		if len(r.Rules) == 0 {
			fmt.Fprintln(out, "No rules yet.")
			return nil
		}
		t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
		for _, x := range r.Rules {
			fmt.Fprintln(t, show(x))
		}
		return t.Flush()
	case "find":
		if *refuse != "" {
			body := map[string]any{"url": *refuse}
			if err := c.call(ctx, "POST", "/api/v1/discover/refused", body, nil); err != nil {
				return err
			}
			fmt.Fprintln(out, "It will not be proposed again.")
			return nil
		}
		if len(words) == 0 {
			return errors.New("otr find WORDS [-in LANGUAGE] | -refuse URL")
		}
		body := map[string]string{"about": strings.Join(words, " "), "lang": *inLanguage}
		if *asJSON {
			return raw("POST", "/api/v1/discover", body)
		}
		var r struct {
			Sites []struct {
				URL, Title, Description string
				Articles                []struct{ Title string }
				By                      []string
			}
		}
		if err := c.call(ctx, "POST", "/api/v1/discover", body, &r); err != nil {
			return err
		}
		if len(r.Sites) == 0 {
			fmt.Fprintln(out, "Nothing new found. Try other words.")
			return nil
		}
		for _, x := range r.Sites {
			fmt.Fprintf(out, "%s  %s\n", x.Title, x.URL)
			if x.Description != "" {
				fmt.Fprintf(out, "  %s\n", x.Description)
			}
			if len(x.Articles) > 0 {
				fmt.Fprintf(out, "  Latest: %s\n", x.Articles[0].Title)
			}
			if len(x.By) > 0 {
				fmt.Fprintf(out, "  Recommended by %s\n", strings.Join(x.By, ", "))
			}
		}
		fmt.Fprintln(out, "Follow one with otr add URL.")
		return nil
	case "follows":
		if len(words) != 1 {
			return errors.New("otr follows ACCOUNT [-only NAME,… | -all] [-folder NAME]")
		}
		if *all || *only != "" {
			body := map[string]any{"account": words[0], "all": *all, "only": splitList(*only)}
			if folder != nil {
				body["folder"] = *folder
			}
			if *asJSON {
				return raw("POST", "/api/v1/sources/follows", body)
			}
			var r struct{ Message string }
			if err := c.call(ctx, "POST", "/api/v1/sources/follows", body, &r); err != nil {
				return err
			}
			fmt.Fprintln(out, r.Message+".")
			return nil
		}
		path := "/api/v1/sources/follows?" + url.Values{"account": {words[0]}}.Encode()
		if *asJSON {
			return raw("GET", path, nil)
		}
		var r struct {
			People []struct {
				Name, Handle string
				Following    bool
			}
			Left int
			More bool
		}
		if err := c.call(ctx, "GET", path, nil, &r); err != nil {
			return err
		}
		t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
		for _, p := range r.People {
			mark := ""
			if p.Following {
				mark = "followed"
			}
			fmt.Fprintf(t, "%s\t%s\t%s\n", p.Handle, p.Name, mark)
		}
		if err := t.Flush(); err != nil {
			return err
		}
		if r.More {
			fmt.Fprintln(out, "There are more: these are the first.")
		}
		if r.Left > 0 {
			fmt.Fprintf(out, "Left out, on networks without a feed: %d.\n", r.Left)
		}
		return nil
	case "add":
		if len(words) > 1 || *themeFile != "" && len(words) == 0 {
			return many(ctx, c, words, *themeFile, folder, true, *asJSON, out)
		}
		if len(words) != 1 {
			return errors.New("otr add URL [-folder NAME] [-list PATH] [-watch PART] [-notify on] [-login NAME] | URL… | -file FILE")
		}
		body := map[string]any{"url": words[0]}
		if given, err := withLogin(); err != nil {
			return err
		} else if given != nil {
			body["login"] = given
		}
		if folder != nil {
			body["folder"] = *folder
		}
		if *part != "" {
			body["list"] = *part
		}
		if *watchPart != "" {
			body["watch"] = *watchPart
		}
		if notify != nil {
			body["notify"] = *notify
		}
		if *asJSON {
			return raw("POST", "/api/v1/sources", body)
		}
		var r struct {
			Source struct{ ID, Name, URL string }
		}
		if err := c.call(ctx, "POST", "/api/v1/sources", body, &r); err != nil {
			return err
		}
		fmt.Fprintf(out, "Following %s (%s), id %s.\n", r.Source.Name, r.Source.URL, r.Source.ID)
		return nil
	case "edition":
		if *asJSON && !*done {
			return raw("GET", "/api/v1/edition", nil)
		}
		var e struct {
			Stories []struct {
				Lead    article
				Also    []article
				Sources int
			}
			More int
		}
		if err := c.call(ctx, "GET", "/api/v1/edition", nil, &e); err != nil {
			return err
		}
		if *done {
			var ids []int64
			for _, st := range e.Stories {
				ids = append(ids, st.Lead.ID)
				for _, a := range st.Also {
					ids = append(ids, a.ID)
				}
			}
			if err := c.call(ctx, "POST", "/api/v1/edition/done", map[string]any{"ids": ids}, nil); err != nil {
				return err
			}
			if !*asJSON {
				fmt.Fprintf(out, "Edition done: %d articles read.\n", len(ids))
			}
			return nil
		}
		if len(e.Stories) == 0 {
			fmt.Fprintln(out, "Nothing new since the last edition.")
			return nil
		}
		t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
		for _, st := range e.Stories {
			also := ""
			if st.Sources > 1 {
				also = fmt.Sprintf("  (%d sources)", st.Sources)
			}
			fmt.Fprintf(t, "%d\t%s\t%s%s\n", st.Lead.ID, st.Lead.Source, st.Lead.Title, also)
		}
		if err := t.Flush(); err != nil {
			return err
		}
		if e.More > 0 {
			fmt.Fprintf(out, "\nAnd %d more: otr list.\n", e.More)
		}
		return nil
	case "watch":
		switch {
		case *news != "":
			path := "/api/v1/items?show=all&new=1&watcher=" + url.QueryEscape(*news)
			var r struct{ Items []article }
			if err := c.call(ctx, "GET", path, nil, &r); err != nil {
				return err
			}
			if err := c.call(ctx, "POST", "/api/v1/watchers/"+url.PathEscape(*news)+"/seen", nil, nil); err != nil {
				return err
			}
			if *asJSON {
				return json.NewEncoder(out).Encode(r)
			}
			t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
			for _, a := range r.Items {
				fmt.Fprintf(t, "%d\t%s\t%s\n", a.ID, a.Source, a.Title)
			}
			if len(r.Items) == 0 {
				fmt.Fprintln(t, "Nothing new.")
			}
			return t.Flush()
		case *devices:
			if *asJSON {
				return raw("GET", "/api/v1/push", nil)
			}
			var r struct {
				Devices []struct{ Name, AllowedAt, Problem string }
			}
			if err := c.call(ctx, "GET", "/api/v1/push", nil, &r); err != nil {
				return err
			}
			if len(r.Devices) == 0 {
				fmt.Fprintln(out, "None. Allow one in the app, on that device: Settings › Notifications.")
			}
			t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
			for _, d := range r.Devices {
				day, _, _ := strings.Cut(d.AllowedAt, "T")
				fmt.Fprintf(t, "%s\tsince %s\t%s\n", d.Name, day, d.Problem)
			}
			return t.Flush()
		case notify != nil:
			if len(words) != 1 {
				return errors.New("otr watch ID -notify on|off")
			}
			if err := c.call(ctx, "PATCH", "/api/v1/watchers/"+url.PathEscape(words[0]), map[string]bool{"notify": *notify}, nil); err != nil {
				return err
			}
			if !*asJSON {
				fmt.Fprintln(out, map[bool]string{true: "It notifies your devices.", false: "It does not notify."}[*notify])
			}
			return nil
		case len(words) > 0:
			if web != nil && len(words) == 1 {
				var r struct{ Watchers []struct{ ID string } }
				if err := c.call(ctx, "GET", "/api/v1/watchers", nil, &r); err != nil {
					return err
				}
				for _, w := range r.Watchers {
					if w.ID != words[0] {
						continue
					}
					if err := c.call(ctx, "PATCH", "/api/v1/watchers/"+url.PathEscape(w.ID), map[string]bool{"web": *web}, nil); err != nil {
						return err
					}
					if !*asJSON {
						fmt.Fprintln(out, map[bool]string{true: "It looks on the web too, three times a day.", false: "It looks in your sources only."}[*web])
					}
					return nil
				}
			}
			var r struct{ Watcher struct{ ID, Name string } }
			body := map[string]any{"words": strings.Join(words, " ")}
			if web != nil {
				body["web"] = *web
			}
			if err := c.call(ctx, "POST", "/api/v1/watchers", body, &r); err != nil {
				return err
			}
			if *asJSON {
				return json.NewEncoder(out).Encode(r)
			}
			fmt.Fprintf(out, "Watching %q (%s).\n", r.Watcher.Name, r.Watcher.ID)
			return nil
		}
		if *asJSON {
			return raw("GET", "/api/v1/watchers", nil)
		}
		var r struct {
			Watchers []struct {
				ID, Name, WebProblem string
				New                  int
				Notify, Web          bool
			}
		}
		if err := c.call(ctx, "GET", "/api/v1/watchers", nil, &r); err != nil {
			return err
		}
		t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
		for _, w := range r.Watchers {
			fmt.Fprintf(t, "%s\t%d new\t%s%s\n", w.ID, w.New, w.Name, map[bool]string{true: "  (notifies)"}[w.Notify]+webOf(w.Web, w.WebProblem))
		}
		return t.Flush()
	case "mute":
		type mute struct {
			ID, Words, Until string
			Hidden           int
		}
		until := func(m mute) string {
			t, err := time.Parse(time.RFC3339, m.Until)
			if err != nil {
				return "until you end it"
			}
			return "until " + t.Local().Format("2 Jan 15:04")
		}
		body := map[string]string{"words": strings.Join(words, " ")}
		switch {
		case *endMute != "":
			path := "/api/v1/mutes/" + url.PathEscape(*endMute)
			if *asJSON {
				return raw("DELETE", path, nil)
			}
			var r struct{ Back int }
			if err := c.call(ctx, "DELETE", path, nil, &r); err != nil {
				return err
			}
			fmt.Fprintf(out, "Ended. Articles back in your lists: %d.\n", r.Back)
			return nil
		case len(words) > 0 && *preview:
			if *asJSON {
				return raw("POST", "/api/v1/mutes/preview", body)
			}
			var r struct {
				Matches int
				Items   []article
			}
			if err := c.call(ctx, "POST", "/api/v1/mutes/preview", body, &r); err != nil {
				return err
			}
			fmt.Fprintf(out, "Unread articles that would leave your lists: %d\n", r.Matches)
			for _, a := range r.Items {
				fmt.Fprintf(out, "  %d  %s · %s\n", a.ID, a.Title, a.Source)
			}
			return nil
		case len(words) > 0:
			body["for"] = cmp.Or(*forWhat, "week")
			path := "/api/v1/mutes?lang=" + language()
			if *asJSON {
				return raw("POST", path, body)
			}
			var r struct{ Mute mute }
			if err := c.call(ctx, "POST", path, body, &r); err != nil {
				return err
			}
			fmt.Fprintf(out, "Muted %s %s (%s). Articles hidden now: %d.\n", r.Mute.Words, until(r.Mute), r.Mute.ID, r.Mute.Hidden)
			return nil
		}
		if *asJSON {
			return raw("GET", "/api/v1/mutes", nil)
		}
		var r struct{ Mutes []mute }
		if err := c.call(ctx, "GET", "/api/v1/mutes", nil, &r); err != nil {
			return err
		}
		if len(r.Mutes) == 0 {
			fmt.Fprintln(out, "Nothing is muted.")
			return nil
		}
		t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
		for _, m := range r.Mutes {
			fmt.Fprintf(t, "%s\t%s\t%s\t%d hidden\n", m.ID, m.Words, until(m), m.Hidden)
		}
		return t.Flush()
	case "ask":
		if len(words) == 0 {
			return errors.New(`otr ask "a question"`)
		}
		body := map[string]string{"question": strings.Join(words, " "), "lang": language()}
		if *asJSON {
			return raw("POST", "/api/v1/ask", body)
		}
		var r struct {
			Answer  string
			Sources []struct {
				N             int
				ID            int64
				Title, Source string
			}
		}
		if err := c.call(ctx, "POST", "/api/v1/ask", body, &r); err != nil {
			return err
		}
		fmt.Fprintln(out, r.Answer)
		if len(r.Sources) > 0 {
			fmt.Fprintln(out)
		}
		for _, s := range r.Sources {
			fmt.Fprintf(out, "[%d] %s · %s (otr read %d)\n", s.N, s.Title, s.Source, s.ID)
		}
		return nil
	case "today":
		l := url.QueryEscape(language())
		switch {
		case prompt != nil:
			if *asJSON {
				return raw("PUT", "/api/v1/today/prompt", map[string]string{"prompt": *prompt})
			}
			var r struct {
				Prompt string
				AI     bool
			}
			if err := c.call(ctx, "PUT", "/api/v1/today/prompt", map[string]string{"prompt": *prompt}, &r); err != nil {
				return err
			}
			switch {
			case r.Prompt == "":
				fmt.Fprintln(out, "Your five are chosen by your signals: sources covering the same news, your rules, what you open.")
			case !r.AI:
				fmt.Fprintln(out, "Saved. The AI is not set up on this server, so your signals choose until it is.")
			default:
				fmt.Fprintln(out, "Saved. otr today -again chooses by it now.")
			}
			return nil
		case *weigh != "" || *how:
			method, weights := "GET", map[string]float64(nil)
			path := "/api/v1/today/how"
			if *weigh != "" {
				method, path, weights = "PUT", "/api/v1/today/signals", map[string]float64{}
				for _, kv := range strings.Split(*weigh, ",") {
					k, v, ok := strings.Cut(strings.TrimSpace(kv), "=")
					f, err := strconv.ParseFloat(v, 64)
					if !ok || err != nil {
						return fmt.Errorf("weigh signals as covered=1.5,recent=0, not %q", kv)
					}
					weights[k] = f
				}
			}
			var body any
			if weights != nil {
				body = weights
			}
			if *asJSON {
				return raw(method, path, body)
			}
			var r struct {
				Signals []struct {
					Kind   string
					Weight float64
				}
				Learned []struct {
					Source     string
					Weight     int
					More, Less int
				}
				Prompt string
				AI     bool
			}
			if err := c.call(ctx, method, path, body, &r); err != nil {
				return err
			}
			names := map[string]string{"covered": "news several of your sources cover", "echo": "follows up something you kept",
				"taste": "sources you open often", "rule": "collected by your rules", "recent": "new"}
			fmt.Fprintln(out, "Your five are the unread articles of the last three days that score best, at most two from a source.")
			fmt.Fprintln(out, "\nWhat counts (0 off, 1 usual, 2 twice):")
			tw := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
			for _, sg := range r.Signals {
				fmt.Fprintf(tw, "  %s\t%g\t%s\n", sg.Kind, sg.Weight, names[sg.Kind])
			}
			if err := tw.Flush(); err != nil {
				return err
			}
			if len(r.Learned) > 0 {
				fmt.Fprintln(out, "\nWhat your corrections taught it:")
				for _, l := range r.Learned {
					fmt.Fprintf(out, "  %s: weight %+d, %d more, %d less\n", l.Source, l.Weight, l.More, l.Less)
				}
			}
			switch {
			case r.Prompt != "" && r.AI:
				fmt.Fprintf(out, "\nThe AI chooses among the best 40 by your prompt: %q\n", r.Prompt)
			case r.Prompt != "":
				fmt.Fprintln(out, "\nYou wrote a prompt, but the AI is not set up: your signals choose.")
			}
			return nil
		case *moreID != 0 || *lessID != 0:
			id, more := *moreID, true
			if *lessID != 0 {
				id, more = *lessID, false
			}
			path := fmt.Sprintf("/api/v1/today/feedback/%d?lang=%s", id, l)
			if *asJSON {
				return raw("POST", path, map[string]bool{"more": more})
			}
			var t today
			return printToday(out, c.call(ctx, "POST", path, map[string]bool{"more": more}, &t), &t)
		case *listProposals:
			if *asJSON {
				return raw("GET", "/api/v1/today/ideas", nil)
			}
			var r struct {
				Proposals []struct {
					Key, Kind, Source, Word string
					More                    bool
					Count                   int
				}
			}
			if err := c.call(ctx, "GET", "/api/v1/today/ideas", nil, &r); err != nil {
				return err
			}
			if len(r.Proposals) == 0 {
				fmt.Fprintln(out, "Nothing to propose yet: correct the five with -more ID or -less ID.")
				return nil
			}
			t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
			for _, p := range r.Proposals {
				what := fmt.Sprintf("mark read articles with %q in the title", p.Word)
				if p.Kind == "source" {
					what = "fewer from " + p.Source
					if p.More {
						what = "more from " + p.Source
					}
				}
				fmt.Fprintf(t, "%s\t%s\t(%d corrections)\n", p.Key, what, p.Count)
			}
			if err := t.Flush(); err != nil {
				return err
			}
			fmt.Fprintln(out, "\notr today -accept KEY, or -refuse KEY.")
			return nil
		case *accept != "" || *refuse != "":
			key, yes := *accept, true
			if key == "" {
				key, yes = *refuse, false
			}
			var r struct{ Applied int }
			if err := c.call(ctx, "POST", "/api/v1/today/ideas/"+url.PathEscape(key), map[string]bool{"accept": yes}, &r); err != nil {
				return err
			}
			switch {
			case *asJSON:
				return json.NewEncoder(out).Encode(r)
			case !yes:
				fmt.Fprintln(out, "Refused; it will not be proposed again.")
			case r.Applied > 0:
				fmt.Fprintf(out, "Done; %d unread articles marked read by the new rule.\n", r.Applied)
			default:
				fmt.Fprintln(out, "Done.")
			}
			return nil
		case try != nil:
			body := map[string]string{"prompt": *try, "lang": language()}
			if *asJSON {
				return raw("POST", "/api/v1/today/prompt/try", body)
			}
			var r struct {
				Picks []struct {
					ID                 int64
					Title, Source, Why string
					Now                bool
				}
				Leaving []struct{ Title, Source string }
			}
			if err := c.call(ctx, "POST", "/api/v1/today/prompt/try", body, &r); err != nil {
				return err
			}
			if len(r.Picks) == 0 {
				fmt.Fprintln(out, "There is no unread article to choose from now.")
				return nil
			}
			for _, p := range r.Picks {
				mark := "+"
				if p.Now {
					mark = " "
				}
				fmt.Fprintf(out, "%s %s · %s\n    %s\n", mark, p.Title, p.Source, p.Why)
			}
			for _, p := range r.Leaving {
				fmt.Fprintf(out, "- %s · %s\n", p.Title, p.Source)
			}
			fmt.Fprintln(out, "\nNothing is saved. To use it: otr today -prompt \"…\", then otr today -again.")
			return nil
		case *draft:
			body := map[string]string{"lang": language()}
			if *asJSON {
				return raw("POST", "/api/v1/today/prompt/draft", body)
			}
			var r struct{ Prompt string }
			if err := c.call(ctx, "POST", "/api/v1/today/prompt/draft", body, &r); err != nil {
				return err
			}
			fmt.Fprintf(out, "%s\n\nTo use it: otr today -prompt \"…\"\n", r.Prompt)
			return nil
		case len(picks) > 0 || len(words) > 0:
			var body []map[string]any
			for _, p := range append(picks, words...) {
				idText, why, _ := strings.Cut(p, ":")
				id, err := strconv.ParseInt(strings.TrimSpace(idText), 10, 64)
				if err != nil {
					return fmt.Errorf("%q is not ID or ID:why", p)
				}
				body = append(body, map[string]any{"id": id, "why": strings.TrimSpace(why)})
			}
			if *asJSON {
				return raw("PUT", "/api/v1/today", map[string]any{"picks": body})
			}
			return printToday(out, c.call(ctx, "PUT", "/api/v1/today", map[string]any{"picks": body}, nil), nil)
		}
		if *skipRest {
			return skipTheRest(ctx, c, *asJSON, out)
		}
		method, path := "GET", "/api/v1/today?lang="+l
		if *again || *lastDays != 0 {
			method, path = "POST", "/api/v1/today/again?lang="+l
		}
		if *lastDays != 0 {
			path += "&days=" + strconv.Itoa(*lastDays)
		}
		if *asJSON {
			return raw(method, path, nil)
		}
		var t today
		return printToday(out, c.call(ctx, method, path, nil, &t), &t)
	case "keep":
		if len(words) == 0 {
			return errors.New("give article ids, or addresses of web pages")
		}
		for _, w := range words {
			in := map[string]any{"category": *category}
			if id, err := strconv.ParseInt(w, 10, 64); err == nil {
				in["itemId"] = id
			} else if strings.Contains(w, ".") {
				in["url"] = w
			} else {
				return fmt.Errorf("%q is neither an article id nor an address", w)
			}
			var r struct {
				Kept struct {
					ID       int64  `json:"id"`
					Title    string `json:"title"`
					Category string `json:"category"`
					LinkOnly bool   `json:"linkOnly"`
				} `json:"kept"`
			}
			if err := c.call(ctx, "POST", "/api/v1/memory", in, &r); err != nil {
				return fmt.Errorf("%s: %w", w, err)
			}
			if *asJSON {
				if err := json.NewEncoder(out).Encode(r); err != nil {
					return err
				}
				continue
			}
			where := r.Kept.Category
			if where == "" {
				where = "not placed yet"
			}
			fmt.Fprintf(out, "%s kept as %d (%s).\n", w, r.Kept.ID, where)
			if r.Kept.LinkOnly {
				fmt.Fprintf(out, "The text of %q could not be read: its title and link are kept. The same command tries again.\n", r.Kept.Title)
			}
		}
		return nil
	case "import":
		if len(words) == 0 {
			var r struct{ Waiting int }
			if *asJSON {
				return raw("GET", "/api/v1/memory/import", nil)
			}
			if err := c.call(ctx, "GET", "/api/v1/memory/import", nil, &r); err != nil {
				return err
			}
			fmt.Fprintf(out, "%d wait for their text.\n", r.Waiting)
			return nil
		}
		if len(words) > 2 {
			return errors.New("otr import FILE [FILE] [-preview]")
		}
		path := "/api/v1/memory/import"
		if *preview {
			path += "/preview"
		}
		var answer json.RawMessage
		if err := c.bring(ctx, path, words, &answer); err != nil {
			return err
		}
		if *asJSON {
			_, err := fmt.Fprintln(out, string(bytes.TrimSpace(answer)))
			return err
		}
		var r struct {
			From                                     string
			Found, Added, WithText, Skipped, Waiting int
			Books, BooksAdded, HighlightsAdded, Feed int
			Later                                    int
		}
		if err := json.Unmarshal(answer, &r); err != nil {
			return err
		}
		if r.Books > 0 {
			fmt.Fprintf(out, "%s: %d books, %d of them new, with %d new highlights.\n", r.From, r.Books, r.BooksAdded, r.HighlightsAdded)
		}
		if r.Found > 0 || r.Books == 0 {
			fmt.Fprintf(out, "%s: %d links, %d with their text.\n", r.From, r.Found, r.WithText)
		}
		switch {
		case *preview && r.Found > 0:
			fmt.Fprintf(out, "%d are new. Nothing changed: the same command without -preview brings them in.\n", r.Added)
		case *preview:
			fmt.Fprintln(out, "Nothing changed: the same command without -preview brings them in.")
		case r.Found > 0:
			fmt.Fprintf(out, "%d brought in; %d wait for their text, read from their pages little by little.\n", r.Added, r.Waiting)
		}
		if r.Later > 0 {
			fmt.Fprintf(out, "%d were still to read, and are for Later.\n", r.Later)
		}
		if r.Skipped > 0 {
			fmt.Fprintf(out, "%d have no web address and no file here, and were left out.\n", r.Skipped)
		}
		if r.Feed > 0 {
			fmt.Fprintf(out, "%d only passed through your feeds, and were left out.\n", r.Feed)
		}
		return nil
	case "memory":
		q := url.Values{}
		if len(words) > 0 {
			q.Set("q", strings.Join(words, " "))
		}
		if *category != "" {
			q.Set("category", *category)
		}
		if *noArticle {
			q.Set("pages", "true")
		}
		path := "/api/v1/memory?" + q.Encode()
		if *asJSON {
			return raw("GET", path, nil)
		}
		var r struct {
			Kept []struct {
				ID                   int64
				Title, Source        string
				Collections          []string
				MarkCount, NoteCount int
			}
		}
		if err := c.call(ctx, "GET", path, nil, &r); err != nil {
			return err
		}
		if len(r.Kept) == 0 {
			fmt.Fprintln(out, "Nothing kept here.")
			return nil
		}
		t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
		for i, k := range r.Kept {
			if i == *n {
				break
			}
			marks := ""
			if k.MarkCount > 0 {
				marks = fmt.Sprintf("%d highlights", k.MarkCount)
			}
			fmt.Fprintf(t, "%d\t%s\t%s\t%s\t%s\n", k.ID, strings.Join(k.Collections, ", "), k.Source, k.Title, marks)
		}
		return t.Flush()
	case "kept":
		list, err := ids()
		if err != nil {
			return err
		}
		path := fmt.Sprintf("/api/v1/memory/%d", list[0])
		if *asJSON {
			return raw("GET", path, nil)
		}
		var r struct {
			Kept struct {
				Title, Source, URL, Category, Note, Content string
				Marks                                       []struct{ Quote, Note string }
			}
		}
		if err := c.call(ctx, "GET", path, nil, &r); err != nil {
			return err
		}
		k := r.Kept
		fmt.Fprintf(out, "%s\n%s · %s\n%s\n", k.Title, k.Source, k.Category, k.URL)
		if k.Note != "" {
			fmt.Fprintf(out, "\nNote: %s\n", k.Note)
		}
		if len(k.Marks) > 0 {
			fmt.Fprintln(out, "\nHighlights:")
			for _, m := range k.Marks {
				fmt.Fprintf(out, "  “%s”\n", m.Quote)
				if m.Note != "" {
					fmt.Fprintf(out, "    %s\n", m.Note)
				}
			}
		}
		fmt.Fprintf(out, "\n%s\n", content.Text(k.Content, 200000))
		var rel struct {
			Related []struct {
				ID    int64
				Title string
			}
			Echoes []echo
		}
		if err := c.call(ctx, "GET", path+"/related", nil, &rel); err != nil {
			return err
		}
		if len(rel.Related) > 0 {
			fmt.Fprintln(out, "\nRelated in your memory:")
			for _, k := range rel.Related {
				fmt.Fprintf(out, "  %d  %s\n", k.ID, k.Title)
			}
		}
		if len(rel.Echoes) > 0 {
			fmt.Fprintln(out, "\nNew about it:")
			for _, e := range rel.Echoes {
				fmt.Fprintf(out, "  %d  %s · %s\n", e.Item.ID, e.Item.Title, e.Item.Source)
			}
		}
		return nil
	case "order":
		if *asJSON {
			return raw("POST", "/api/v1/memory/order", nil)
		}
		var r struct {
			Placed   int
			Unplaced int
		}
		if err := c.call(ctx, "POST", "/api/v1/memory/order", nil, &r); err != nil {
			return err
		}
		fmt.Fprintf(out, "%d placed; %d not placed yet.\n", r.Placed, r.Unplaced)
		return nil
	case "highlight":
		if len(words) < 2 {
			return errors.New("otr highlight KEPT-ID WORDS…")
		}
		var r struct{ Mark struct{ ID int64 } }
		if err := c.call(ctx, "POST", "/api/v1/memory/"+url.PathEscape(words[0])+"/marks", map[string]any{"quote": strings.Join(words[1:], " ")}, &r); err != nil {
			return err
		}
		fmt.Fprintf(out, "Highlighted (%d).\n", r.Mark.ID)
		return nil
	case "highlights":
		for _, a := range []struct{ id, again string }{{*soonID, "soon"}, {*laterID, "later"}, {*neverID, "never"}} {
			if a.id != "" {
				return c.call(ctx, "PATCH", "/api/v1/marks/"+url.PathEscape(a.id), map[string]any{"again": a.again}, nil)
			}
		}
		if *askID != "" {
			return c.call(ctx, "PATCH", "/api/v1/marks/"+url.PathEscape(*askID), map[string]any{"question": strings.Join(words, " ")}, nil)
		}
		if *rm != "" {
			return c.call(ctx, "DELETE", "/api/v1/marks/"+url.PathEscape(*rm), nil, nil)
		}
		path := "/api/v1/memory/given-back?limit=" + strconv.Itoa(min(max(*n, 1), 20))
		if *category != "" {
			path += "&category=" + url.QueryEscape(*category)
		}
		if *asJSON {
			return raw("GET", path, nil)
		}
		var r struct {
			Marks []struct {
				ID                 int64
				Quote, Note, Title string
			}
		}
		if err := c.call(ctx, "GET", path, nil, &r); err != nil {
			return err
		}
		if len(r.Marks) == 0 {
			fmt.Fprintln(out, "You have not highlighted anything yet.")
		}
		for _, m := range r.Marks {
			fmt.Fprintf(out, "“%s”\n  %s (%d)\n", m.Quote, m.Title, m.ID)
			if m.Note != "" {
				fmt.Fprintf(out, "  Your note: %s\n", m.Note)
			}
			fmt.Fprintln(out)
		}
		return nil
	case "echoes":
		if *asJSON {
			return raw("GET", "/api/v1/memory/echoes", nil)
		}
		var r struct{ Echoes []echo }
		if err := c.call(ctx, "GET", "/api/v1/memory/echoes", nil, &r); err != nil {
			return err
		}
		if len(r.Echoes) == 0 {
			fmt.Fprintln(out, "Nothing new about what you kept.")
			return nil
		}
		t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
		for i, e := range r.Echoes {
			if i == *n {
				break
			}
			fmt.Fprintf(t, "%d\t%s\t%s\tfollows up %d %q\n", e.Item.ID, e.Item.Source, e.Item.Title, e.Kept.ID, e.Kept.Title)
		}
		return t.Flush()
	case "search":
		if *use != "" {
			if *asJSON {
				return raw("PUT", "/api/v1/search", map[string]string{"use": *use})
			}
			if err := c.call(ctx, "PUT", "/api/v1/search", map[string]string{"use": *use}, nil); err != nil {
				return err
			}
		}
		if *asJSON {
			return raw("GET", "/api/v1/search", nil)
		}
		var r struct {
			Use, Model, Name string
			Days             int
			Articles, Kept   struct{ Done, All int }
		}
		if err := c.call(ctx, "GET", "/api/v1/search", nil, &r); err != nil {
			return err
		}
		switch r.Use {
		case "builtin":
			fmt.Fprintln(out, "Search by meaning: the model built into Read (multilingual; nothing leaves the server).")
		case "external":
			fmt.Fprintf(out, "Search by meaning: the external model %s.\n", r.Model)
		default:
			fmt.Fprintln(out, "Search by words alone: no model.")
		}
		fmt.Fprintf(out, "Articles of the last %d days and saved: %d of %d have vectors.\nKept: %d of %d.\n",
			r.Days, r.Articles.Done, r.Articles.All, r.Kept.Done, r.Kept.All)
		return nil
	case "know":
		if len(words) == 0 {
			return errors.New(`otr know [-ai] "a subject"`)
		}
		body := map[string]any{"subject": strings.Join(words, " "), "answer": *withAI, "lang": language()}
		if *asJSON {
			return raw("POST", "/api/v1/memory/ask", body)
		}
		var r struct {
			Subject string
			Kept    []struct {
				ID                      int64
				Title, Source, Category string
				KeptAt                  time.Time
			}
			Quotes []struct {
				Quote, Note, Title string
				Kept               int64 `json:"keptId"`
			}
			Counts      struct{ Kept, Quotes, Notes int }
			First, Last *time.Time
			Fresh       []struct {
				ID            int64
				Title, Source string
			}
			Answer string
			Cited  []struct {
				N             int
				ID            int64
				Title, Source string
			}
		}
		if err := c.call(ctx, "POST", "/api/v1/memory/ask", body, &r); err != nil {
			return err
		}
		if len(r.Kept) == 0 {
			fmt.Fprintf(out, "You kept nothing about %q yet.\n", r.Subject)
		} else {
			fmt.Fprintf(out, "About %q you kept %d, with %d highlights and %d notes, from %s to %s.\n", r.Subject, r.Counts.Kept,
				r.Counts.Quotes, r.Counts.Notes, r.First.Local().Format("2 Jan 2006"), r.Last.Local().Format("2 Jan 2006"))
		}
		if r.Answer != "" {
			fmt.Fprintf(out, "\n%s\n", r.Answer)
			for _, s := range r.Cited {
				fmt.Fprintf(out, "[%d] %s · %s (otr kept %d)\n", s.N, s.Title, s.Source, s.ID)
			}
		}
		if len(r.Quotes) > 0 {
			fmt.Fprintln(out, "\nYour words:")
			for _, q := range r.Quotes {
				fmt.Fprintf(out, "  “%s” (%s)\n", q.Quote, q.Title)
				if q.Note != "" {
					fmt.Fprintf(out, "    %s\n", q.Note)
				}
			}
		}
		if len(r.Kept) > 0 {
			fmt.Fprintln(out, "\nKept:")
			t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
			for _, k := range r.Kept {
				fmt.Fprintf(t, "  %d\t%s\t%s\t%s\t%s\n", k.ID, k.KeptAt.Local().Format("2006-01-02"), k.Category, k.Source, k.Title)
			}
			if err := t.Flush(); err != nil {
				return err
			}
		}
		if len(r.Fresh) > 0 {
			fmt.Fprintln(out, "\nNew about it:")
			for _, f := range r.Fresh {
				fmt.Fprintf(out, "  %d  %s · %s\n", f.ID, f.Title, f.Source)
			}
		}
		return nil
	case "export":
		if len(words) > 0 {
			return errors.New("otr export [-markdown] [-o FILE], or otr export -into FOLDER")
		}
		if *into != "" {
			return exportInto(ctx, c, *into, out)
		}
		format, ext := "json", ".json"
		if *markdown {
			format, ext = "markdown", ".zip"
		}
		to := *outFile
		if to == "" {
			to = "read-memory-" + time.Now().Format("2006-01-02") + ext
		}
		n, err := c.download(ctx, "/api/v1/memory/export?format="+format, to)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Wrote %s (%d bytes).\n", to, n)
		return nil
	case "categories":
		if *asJSON {
			return raw("GET", "/api/v1/memory/categories", nil)
		}
		var r struct {
			Categories []struct {
				Path string
				N    int
			}
			Unplaced int
		}
		if err := c.call(ctx, "GET", "/api/v1/memory/categories", nil, &r); err != nil {
			return err
		}
		t := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
		for _, cat := range r.Categories {
			fmt.Fprintf(t, "%d\t%s\n", cat.N, cat.Path)
		}
		if r.Unplaced > 0 {
			fmt.Fprintf(t, "%d\t(not placed: otr memory -category -)\n", r.Unplaced)
		}
		return t.Flush()
	case "place":
		list, err := ids()
		if err != nil {
			return err
		}
		for _, id := range list {
			if err := c.call(ctx, "PATCH", fmt.Sprintf("/api/v1/memory/%d", id), map[string]any{"category": *category}, nil); err != nil {
				return fmt.Errorf("%d: %w", id, err)
			}
		}
		if !*asJSON {
			fmt.Fprintf(out, "%d placed in %q.\n", len(list), *category)
		}
		return nil
	case "mail":
		path, method, body := "/api/v1/mail", "GET", any(nil)
		switch {
		case *check:
			path, method = "/api/v1/mail/check", "POST"
		case *mailAddress == "new":
			path, method = "/api/v1/mail/address", "POST"
		case *mailAddress == "off":
			path, method = "/api/v1/mail/address", "DELETE"
		case *mailAddress != "":
			return errors.New(`-address is "new" or "off"`)
		case *follow != "" || *dismiss != "":
			in := map[string]any{"follow": splitList(*follow), "dismiss": splitList(*dismiss)}
			if folder != nil {
				in["folder"] = *folder
			}
			path, method, body = "/api/v1/mail/senders", "POST", in
		}
		if *asJSON {
			return raw(method, path, body)
		}
		var v struct {
			Connected                      bool
			Address, Folder, Mode, Problem string
			Letters                        string
			CheckedAt                      *time.Time
			Senders                        []struct {
				Address, Name, LastSubject string
				PerWeek                    float64
				Following, Dismissed       bool
			}
		}
		if err := c.call(ctx, method, path, body, &v); err != nil {
			return err
		}
		if !v.Connected {
			fmt.Fprintln(out, "No mailbox is connected. Connect one in the app, on the Sources page.")
			return nil
		}
		fmt.Fprintf(out, "%s, %s (%s)", v.Address, v.Folder, v.Mode)
		if v.CheckedAt != nil {
			fmt.Fprintf(out, ", read %s", v.CheckedAt.Local().Format("2 Jan 15:04"))
		}
		fmt.Fprintln(out)
		if v.Letters != "" {
			fmt.Fprintf(out, "Subscribe with %s: who writes there is followed.\n", v.Letters)
		}
		if v.Problem != "" {
			fmt.Fprintln(out, v.Problem)
		}
		for _, x := range v.Senders {
			mark := "  "
			switch {
			case x.Following:
				mark = "✓ "
			case x.Dismissed:
				mark = "× "
			}
			fmt.Fprintf(out, "%s%s <%s>  %.1f a week  «%s»\n", mark, x.Name, x.Address, x.PerWeek, x.LastSubject)
		}
		return nil
	case "services":
		if len(words) > 1 {
			return errors.New("name one service: notion, folder or hook")
		}
		if len(words) == 0 && (len(service) > 0 || *sync) {
			return errors.New("name the service: notion, folder or hook")
		}
		var list []serviceState
		if len(words) == 0 {
			if *asJSON {
				return raw("GET", "/api/v1/services", nil)
			}
			var v struct{ Services []serviceState }
			if err := c.call(ctx, "GET", "/api/v1/services", nil, &v); err != nil {
				return err
			}
			list = v.Services
		} else {
			at := "/api/v1/services/" + url.PathEscape(words[0])
			var v serviceState
			if len(service) > 0 {
				if *asJSON && !*sync {
					return raw("PUT", at+"/choices", service)
				}
				if err := c.call(ctx, "PUT", at+"/choices", service, &v); err != nil {
					return err
				}
			}
			if *sync || len(service) == 0 {
				if !*sync {
					var all struct{ Services []serviceState }
					if err := c.call(ctx, "GET", "/api/v1/services", nil, &all); err != nil {
						return err
					}
					for _, s := range all.Services {
						if s.Name == words[0] {
							v = s
						}
					}
					if v.Name == "" {
						return errors.New("the services are notion, folder and hook")
					}
					if *asJSON {
						return json.NewEncoder(out).Encode(v)
					}
				} else if *asJSON {
					return raw("POST", at+"/send", nil)
				} else if err := c.call(ctx, "POST", at+"/send", nil, &v); err != nil {
					return err
				}
			}
			list = append(list, v)
		}
		for _, s := range list {
			s.print(out)
		}
		return nil
	case "opentodo":
		switch {
		case *sync:
			if *asJSON {
				return raw("POST", "/api/v1/opentodo/sync", nil)
			}
			var d struct {
				Sent, DoneHere, DoneThere int
				Problem                   string
			}
			if err := c.call(ctx, "POST", "/api/v1/opentodo/sync", nil, &d); err != nil {
				return err
			}
			fmt.Fprintf(out, "%d sent, %d read here (done in OpenTodo), %d done in OpenTodo (read here).\n", d.Sent, d.DoneHere, d.DoneThere)
			if d.Problem != "" {
				fmt.Fprintln(out, d.Problem)
			}
			return nil
		case len(words) > 0:
			list, err := ids()
			if err != nil {
				return err
			}
			for _, id := range list {
				var it struct{ Task, Digest string }
				if err := c.call(ctx, "POST", fmt.Sprintf("/api/v1/items/%d/opentodo", id), nil, &it); err != nil {
					return fmt.Errorf("%d: %w", id, err)
				}
				if it.Digest != "" {
					fmt.Fprintf(out, "%d: in the digest %s  %s\n", id, it.Digest, it.Task)
				} else {
					fmt.Fprintf(out, "%d: %s\n", id, it.Task)
				}
			}
			return nil
		case len(otd) > 0:
			var v struct{ Choices map[string]any }
			if err := c.call(ctx, "GET", "/api/v1/opentodo", nil, &v); err != nil {
				return err
			}
			for k, x := range otd {
				v.Choices[k] = x
			}
			if *asJSON {
				return raw("PUT", "/api/v1/opentodo/choices", v.Choices)
			}
			if err := c.call(ctx, "PUT", "/api/v1/opentodo/choices", v.Choices, nil); err != nil {
				return err
			}
			fmt.Fprintln(out, "Changed.")
			return nil
		}
		if *asJSON {
			return raw("GET", "/api/v1/opentodo", nil)
		}
		var v struct {
			Linked     bool
			URL        string
			Account    string
			Problem    string
			Sent, Open int
			Choices    struct {
				Moments              []string
				Shape, Link          string
				Project, ProjectName string
				Back, Forth          bool
			}
			Passages []struct {
				Item        int64
				Title, Kind string
				At          time.Time
			}
		}
		if err := c.call(ctx, "GET", "/api/v1/opentodo", nil, &v); err != nil {
			return err
		}
		if !v.Linked {
			fmt.Fprintln(out, "Not linked. Link your OpenTodo in the app, in Settings › OpenTodo.")
			return nil
		}
		ch := v.Choices
		project := ch.ProjectName
		if project == "" {
			project = "the Inbox"
		}
		moments := strings.Join(ch.Moments, ", ")
		if moments == "" {
			moments = "only by hand"
		}
		fmt.Fprintf(out, "Linked to %s as %s. %d sent, %d open.\n", v.URL, v.Account, v.Sent, v.Open)
		fmt.Fprintf(out, "Goes: %s. Shape: %s, in %s, links to %s. Done there is read here: %t. Read here is done there: %t.\n",
			moments, ch.Shape, project, ch.Link, ch.Back, ch.Forth)
		if v.Problem != "" {
			fmt.Fprintf(out, "Last time: %s\n", v.Problem)
		}
		for _, p := range v.Passages {
			fmt.Fprintf(out, "  %s  %-8s  %d  %s\n", p.At.Local().Format("2006-01-02 15:04"), p.Kind, p.Item, p.Title)
		}
		return nil
	case "mcp":
		snippet := map[string]any{"mcpServers": map[string]any{"opentodoread": map[string]any{
			"type": "http", "url": strings.TrimRight(c.URL, "/") + "/mcp",
			"headers": map[string]string{"Authorization": "Bearer " + c.Token},
		}}}
		raw, _ := json.MarshalIndent(snippet, "", "  ")
		fmt.Fprintf(out, "%s\n\nWith Claude Code: claude mcp add --transport http --scope user opentodoread %s/mcp --header \"Authorization: Bearer %s\"\n",
			raw, strings.TrimRight(c.URL, "/"), c.Token)
		return nil
	}
	return fmt.Errorf("no command %q\n\n%s", cmd, usage)
}

// language is the reader's language for answers, from LANG: Italian or English.
// laterUntil turns tonight, tomorrow, weekend or someday into what the server takes, as the app does: tonight at 19,
// tomorrow at 8, Saturday at 9, in local time. A time in RFC 3339 and "" (take back) pass as they are.
func laterUntil(when string, now time.Time) (string, error) {
	at := func(days, hour int) string {
		d := now.AddDate(0, 0, days)
		return time.Date(d.Year(), d.Month(), d.Day(), hour, 0, 0, 0, now.Location()).Format(time.RFC3339)
	}
	switch when {
	case "", "someday":
		return when, nil
	case "tonight":
		if now.Hour() >= 19 {
			return "", errors.New("it is already evening: try tomorrow")
		}
		return at(0, 19), nil
	case "tomorrow":
		return at(1, 8), nil
	case "weekend":
		days := (int(time.Saturday) - int(now.Weekday()) + 7) % 7
		if days == 0 {
			days = 7
		}
		return at(days, 9), nil
	}
	if _, err := time.Parse(time.RFC3339, when); err != nil {
		return "", fmt.Errorf("-until is tonight, tomorrow, weekend, someday, \"\" or a time like 2026-12-24T18:00:00+01:00")
	}
	return when, nil
}

func language() string {
	if strings.HasPrefix(strings.ToLower(os.Getenv("LANG")), "it") {
		return "it"
	}
	return "en"
}

// today is the answer of /api/v1/today.
type today struct {
	Picks []struct {
		article
		Why     string `json:"why"`
		Skipped bool   `json:"skipped"`
	} `json:"picks"`
	By       string `json:"by"`
	Note     string `json:"note"`
	Upcoming []struct {
		article
		Why string `json:"why"`
	} `json:"upcoming"`
	Waiting []article `json:"waiting"`
	Away    *struct {
		Days int `json:"days"`
		Rest int `json:"rest"`
	} `json:"away"`
}

func printToday(out io.Writer, err error, t *today) error {
	if err != nil {
		return err
	}
	if t == nil {
		fmt.Fprintln(out, "Chosen. otr today shows them.")
		return nil
	}
	tw := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	waiting := func() error {
		if len(t.Waiting) == 0 {
			return nil
		}
		fmt.Fprintln(out, "\nWaiting under To read:")
		for _, w := range t.Waiting {
			fmt.Fprintf(tw, "%d\t%s\t%s\n", w.ID, w.Source, w.Title)
		}
		return tw.Flush()
	}
	if len(t.Picks) == 0 {
		fmt.Fprintln(out, "Nothing unread to choose from.")
		return waiting()
	}
	for _, p := range t.Picks {
		mark := " "
		if p.Skipped {
			mark = "×"
		} else if p.Read {
			mark = "✓"
		}
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\n", p.ID, mark, p.Source, p.Title, p.Why)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	by := map[string]string{"rules": "your signals", "ai": "the AI, by your prompt", "agent": "an agent, or you"}[t.By]
	fmt.Fprintf(out, "\nChosen by %s. otr read ID to read one.\n", by)
	if t.Away != nil {
		fmt.Fprintf(out, "They are from the last %d days. The rest: %d articles, which otr today -skip-rest skips.\n", t.Away.Days, t.Away.Rest)
	}
	if len(t.Upcoming) > 0 {
		fmt.Fprintln(out, "\nNext, if you refuse one (-less ID):")
		for _, n := range t.Upcoming {
			fmt.Fprintf(tw, "%d\t%s\t%s\t%s\n", n.ID, n.Source, n.Title, n.Why)
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}
	if err := waiting(); err != nil {
		return err
	}
	if t.Note != "" {
		fmt.Fprintf(out, "The AI did not choose: %s\n", t.Note)
	}
	return nil
}

// echo is a new article that follows up something kept.
type echo struct {
	Kept struct {
		ID    int64
		Title string
	}
	Item struct {
		ID            int64
		Title, Source string
	}
}

// splitList reads "a, b,c" as its items.
func splitList(v string) []string {
	out := []string{}
	for x := range strings.SplitSeq(v, ",") {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}

// shellWord is s as one word of a shell, to paste.
func shellWord(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// ruleCond is a condition of a rule as the server says it.
type ruleCond struct {
	Field   string   `json:"field"`
	Not     bool     `json:"not"`
	Values  []string `json:"values"`
	Minutes int      `json:"minutes"`
}

// ruleActionOut is an action of a rule as the server says it.
type ruleActionOut struct {
	Do    string `json:"do"`
	Label string `json:"label"`
	Until string `json:"until"`
}

// ruleCondition reads an -if: title=sqlite,database, not-source=ID or longer=40. A comma in quotes is part of a word.
func ruleCondition(v string) (map[string]any, error) {
	field, value, ok := strings.Cut(v, "=")
	if !ok || strings.TrimSpace(value) == "" {
		return nil, fmt.Errorf("%q: write a condition as title=sqlite,database or longer=40", v)
	}
	if field == "longer" || field == "shorter" {
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return nil, fmt.Errorf("%q: %s takes minutes", v, field)
		}
		return map[string]any{"field": field, "minutes": n}, nil
	}
	if field == "paid" {
		switch strings.TrimSpace(value) {
		case "yes":
			return map[string]any{"field": field}, nil
		case "no":
			return map[string]any{"field": field, "not": true}, nil
		}
		return nil, fmt.Errorf("%q: paid is yes or no", v)
	}
	if name := strings.TrimPrefix(field, "not-"); name == "about" { // a description, commas and all
		c := map[string]any{"field": name, "values": []string{value}}
		if name != field {
			c["not"] = true
		}
		return c, nil
	}
	quoted := false
	values := strings.FieldsFunc(value, func(r rune) bool {
		if r == '"' {
			quoted = !quoted
		}
		return r == ',' && !quoted
	})
	c := map[string]any{"field": strings.TrimPrefix(field, "not-"), "values": values}
	if strings.HasPrefix(field, "not-") {
		c["not"] = true
	}
	return c, nil
}

// ruleAction reads a -do: read, keep, label=NAME or later=weekend.
func ruleAction(v string) (map[string]any, error) {
	do, value, _ := strings.Cut(v, "=")
	a := map[string]any{"do": do}
	switch {
	case do == "label" && value != "":
		a["label"] = value
	case do == "later" && value != "":
		a["until"] = value
	case do == "label" || value != "":
		return nil, fmt.Errorf("%q: an action is read, keep, label=NAME or later=tomorrow, weekend or someday", v)
	}
	return a, nil
}

// looks says whether a rule waits for the pages of articles, and no AI.
func looks(when []ruleCond) bool {
	has := func(field string) bool {
		return slices.ContainsFunc(when, func(c ruleCond) bool { return c.Field == field })
	}
	return has("paid") && !has("about")
}

func sayConditions(when []ruleCond) string {
	var all []string
	for _, c := range when {
		switch {
		case c.Field == "paid" && c.Not:
			all = append(all, "not behind a paywall")
		case c.Field == "paid":
			all = append(all, "behind a paywall")
		case c.Minutes > 0:
			all = append(all, fmt.Sprintf("%s than %d min", c.Field, c.Minutes))
		case c.Not:
			all = append(all, "no "+c.Field+" "+strings.Join(c.Values, ", "))
		default:
			all = append(all, c.Field+" "+strings.Join(c.Values, " or "))
		}
	}
	return strings.Join(all, " and ")
}

// ruleArgs is a rule as -if and -do, to paste in a shell.
func ruleArgs(when []ruleCond, then []ruleActionOut) string {
	var b strings.Builder
	arg := func(flag, v string) {
		b.WriteString(" " + flag + " '" + strings.ReplaceAll(v, "'", `'\''`) + "'")
	}
	for _, c := range when {
		name := c.Field
		if name == "paid" {
			if c.Not {
				arg("-if", "paid=no")
			} else {
				arg("-if", "paid=yes")
			}
			continue
		}
		if c.Not {
			name = "not-" + name
		}
		if c.Minutes > 0 {
			arg("-if", name+"="+strconv.Itoa(c.Minutes))
		} else {
			arg("-if", name+"="+strings.Join(c.Values, ","))
		}
	}
	for _, a := range then {
		if v := a.Label + a.Until; v != "" {
			arg("-do", a.Do+"="+v)
		} else {
			arg("-do", a.Do)
		}
	}
	return b.String()
}

func sayActions(then []ruleActionOut) string {
	var all []string
	for _, a := range then {
		all = append(all, strings.TrimSpace(a.Do+" "+a.Label+a.Until))
	}
	return strings.Join(all, ", ")
}

// serviceState is one of the other services, as the server tells it.
type serviceState struct {
	Name      string   `json:"name"`
	Connected bool     `json:"connected"`
	Account   string   `json:"account,omitempty"`
	Address   string   `json:"address,omitempty"`
	Sent      int      `json:"sent"`
	Waiting   int      `json:"waiting"`
	Problem   string   `json:"problem,omitempty"`
	Choices   *choices `json:"choices,omitempty"`
	Refused   []struct {
		ID    int64  `json:"id"`
		Title string `json:"title"`
		Why   string `json:"why"`
	} `json:"refused"`
}

type choices struct {
	What string `json:"what"`
	Text bool   `json:"text"`
}

func (s serviceState) print(out io.Writer) {
	if !s.Connected || s.Choices == nil {
		fmt.Fprintf(out, "%-8s not connected (in the app: Settings › Other services)\n", s.Name)
		return
	}
	what, with := "all you keep", "with its text"
	if s.Choices.What == "marked" {
		what = "what has a highlight or a note"
	}
	if !s.Choices.Text {
		with = "without its text"
	}
	fmt.Fprintf(out, "%-8s %s  %s\n", s.Name, s.Account, s.Address)
	fmt.Fprintf(out, "         %s, %s: %d there, %d to go\n", what, with, s.Sent, s.Waiting)
	if s.Problem != "" {
		fmt.Fprintf(out, "         %s\n", s.Problem)
	}
	for _, r := range s.Refused {
		fmt.Fprintf(out, "         not taken: %d  %s (%s)\n", r.ID, r.Title, r.Why)
	}
}

// folderOrder is one folder of an arrangement, with the ids of its first sources.
type folderOrder struct {
	Folder  string   `json:"folder"`
	Sources []string `json:"sources"`
}

// arrangement reads FOLDER or FOLDER:ID,ID words. A folder may have a colon in its name: the ids are after the last.
func arrangement(words []string) []folderOrder {
	all := []folderOrder{}
	for _, w := range words {
		f := folderOrder{Folder: w, Sources: []string{}}
		if i := strings.LastIndex(w, ":"); i >= 0 && !strings.Contains(w[i:], " ") {
			f.Folder, f.Sources = w[:i], strings.Split(w[i+1:], ",")
		}
		all = append(all, f)
	}
	return all
}

// webOf says that a watcher looks on the web, and what keeps it from doing so.
func webOf(web bool, problem string) string {
	switch {
	case !web:
		return ""
	case problem != "":
		return "  (on the web too: " + problem + ")"
	}
	return "  (on the web too)"
}
