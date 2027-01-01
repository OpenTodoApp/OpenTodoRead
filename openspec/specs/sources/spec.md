# sources Specification

## Purpose
The sources a person follows: adding, fetching, organising in folders, OPML, and managing them.

## Requirements

### Requirement: Adding a source from any address

A person SHALL add a source by the address of a feed or of a page that names or links one, with an optional folder. The feed
SHALL be fetched at once and its items shown.

#### Scenario: A site

- **WHEN** a person adds `https://example.com/` and its page names `/feed.xml`
- **THEN** the source is `https://example.com/feed.xml`, with its title and its items

#### Scenario: No feed

- **WHEN** the address is neither a feed nor a page that names or links one, and it has no list of articles
- **THEN** the answer is 422 `no_feed`, saying so

#### Scenario: A private address

- **WHEN** the address resolves to a private, local or special address and the owner did not allow the local network
- **THEN** the answer is 403 `private_address` and no request reaches it

### Requirement: Fetching is polite

Each source SHALL be fetched with a conditional request, as often as the follower who wants it most often: by default
every 30 minutes, plus up to a tenth of that at random so that sources do not all ask at once. After a failure the wait
SHALL double, up to a day, and the source SHALL show that it could not be fetched, with a button to try now. When the
server asks to wait (`Retry-After` with 429 or 503), the wait SHALL be at least that, up to a day; when it says the
feed is gone (410), a day. A feed that moved for good (301 or 308) SHALL be fetched at its new address from then on. A
fetch stopped before it ends SHALL not count as a failure, and a source SHALL never be fetched twice at once.

#### Scenario: Not modified

- **WHEN** the feed answers 304
- **THEN** nothing changes and the next fetch is at the source's usual interval

#### Scenario: Moved for good

- **WHEN** the feed answers 301 to a new address
- **THEN** the source is fetched at the new address from then on, and a 302 changes nothing

#### Scenario: Asked to wait

- **WHEN** the feed answers 429 with `Retry-After: 7200`
- **THEN** the next fetch is two hours later

#### Scenario: Numeric ids

- **WHEN** a JSON Feed has articles with the ids 1, 10 and 100
- **THEN** they are three articles

#### Scenario: A slow feed does not hold the others

- **WHEN** one feed takes long to answer while other sources are due
- **THEN** the others are fetched meanwhile by the free workers, and the slow one is not asked again until it answers

### Requirement: Broken compression

An answer whose gzip data is whole and passes its checksum SHALL be read, whatever bytes follow it. When it cannot be
unpacked, the address SHALL be asked once more without compression, unless the server answered with an error status, which
is then the error shown. When that fails too, the source's error SHALL say that the compression is broken, how many bytes
came, of what type and how they start.

#### Scenario: Bytes after the end

- **WHEN** a feed's gzip data is followed by bytes that are not gzip
- **THEN** its articles are read as usual, with one request

#### Scenario: Not gzip at all

- **WHEN** an answer is labelled gzip and is not, and the same address without compression is sound
- **THEN** its articles are read from the second answer

#### Scenario: Broken both times

- **WHEN** both answers cannot be unpacked
- **THEN** the source shows the error with the size, the type and the first bytes of what the server sent

### Requirement: OPML in and out

A person SHALL export what they follow as OPML, with folders, and import an OPML file of up to 2 MB. An import SHALL
skip, and count, every address the fetcher would refuse, and SHALL stop at the most sources a server follows.

#### Scenario: Import

- **WHEN** a file with 200 feeds in folders is imported
- **THEN** the 200 sources appear in their folders and are fetched in the background; addresses that are not http or
  https are skipped and counted

#### Scenario: Private addresses in a list

- **WHEN** a list names a feed at a private or local address and the local network is not allowed
- **THEN** that feed is skipped and counted, not kept as a source that fails for ever

### Requirement: Content is safe and private

Articles SHALL be shown without scripts, styles, frames or event handlers, with links that send no referrer, and with
images loaded through this server. The server SHALL keep the images it fetched on disk, up to 256 MB, dropping those
used least recently, so that a site is not asked again for an image it already gave.

#### Scenario: An image

- **WHEN** an article has an image
- **THEN** the browser loads it from this server, which fetches it only with a valid signature

#### Scenario: The same image again

- **WHEN** an image the server fetched is asked for again
- **THEN** the server answers from its disk and the site is not asked

### Requirement: Managing sources

The settings SHALL list every source the person follows with its folder and the outcome of its last fetch, and SHALL let
the person fetch it now, rename it, move it to a folder and unfollow it. Unfollowing SHALL ask for a second click.

#### Scenario: A failing source

- **WHEN** a source could not be fetched
- **THEN** its row says so in one line, with the whole reason on hover, and offers to fetch it now

#### Scenario: Moving a source

- **WHEN** a person edits a source and gives it the folder Languages
- **THEN** the source is listed under Languages in the sidebar

### Requirement: Choosing how often

A person SHALL choose how often their sources are fetched, from 15 minutes to once a day, and MAY choose differently
for one source. A change SHALL bring a source's next fetch forward when it is now due sooner. A person SHALL be able to
ask for all their sources at once; a source fetched in the last minute SHALL NOT be fetched again for it. On the
public demo the intervals SHALL NOT be changed.

#### Scenario: One source more often

- **WHEN** a person who fetches every hour chooses every 15 minutes for one source
- **THEN** that source is fetched every 15 minutes and the others every hour

#### Scenario: Everything now

- **WHEN** a person asks to fetch all now, and one of their sources was fetched seconds ago
- **THEN** the others are fetched in the next pass and that one is not

### Requirement: Caring for many sources

The reader SHALL show, for each source a person follows, its articles in each of the last 8 weeks and those the person
opened, its articles and opened in the last 30 days, and its care group: broken when its last fetch failed, quiet when
nothing came in 30 days, never when the person has followed it
for a week, it wrote at least 3 articles in 30 days and none was opened, loved when the person
opened at least 2 and at least 40% of them or gave it more room in the five. A summary SHALL count the sources, the
folders, each care group and the last week. A person SHALL make one change to many sources at once: their folder, how
often they are fetched, their weight in the five, or unfollowing them. The page SHALL name only the care groups that have a source in them, and the boxes to choose several sources SHALL show once
the person asks to select. All of it SHALL be on the API, the MCP server and
the CLI.

#### Scenario: Sources never read

- **WHEN** a source wrote 20 articles in 30 days and the person opened none
- **THEN** it is in the group "never", and the card says so in a sentence with what the person can do

#### Scenario: Moving many sources

- **WHEN** a person selects 12 sources and moves them to "Notizie"
- **THEN** all 12 are in "Notizie", and one request did it

#### Scenario: Two changes at once

- **WHEN** an agent asks to move sources and change their weight in the same call
- **THEN** the request is refused with a reason

#### Scenario: All is well

- **WHEN** every source fetches and is read
- **THEN** no group of zero is shown

#### Scenario: Just followed

- **WHEN** a person followed a source today and has opened none of its articles
- **THEN** it is not in the group "never"

### Requirement: Seeing a source before following it

Before following an address, the reader SHALL show what it would bring without following it: the feed found, its
description, about how many articles it writes a day, a week, a month or a year and how long each takes to read, its latest articles, the person's folder it
fits by the articles that are alike, and the sites it cites most. Its text SHALL be data and never reach an AI as an
instruction.

#### Scenario: A preview

- **WHEN** a person types the address of a site about whales and already has a folder of sources about nature
- **THEN** they see its latest articles, how much it writes, that it would land in that folder, and the sites it cites,
  and nothing is followed until they choose to

#### Scenario: Not an address

- **WHEN** a person types words that are not an address, or the address of a page without a feed
- **THEN** they read, in their language, what to write instead

### Requirement: Newsletters from the person's mailbox

A signed-in person SHALL be able to connect their own mailbox over IMAP with an address, a server (guessed from the
address when left out), a user and a password. Read SHALL try it before saving it, send the password only over TLS
(port 993, or STARTTLS on any other port), keep the password in the secrets file and never in the database or an
answer, and never change the mailbox: it examines the folder and reads messages without marking them. Connecting and
disconnecting SHALL be done by a person in the app, not with a token, and are closed on the public demo.

#### Scenario: Connect

- **WHEN** a person gives a mailbox with a right password
- **THEN** the mailbox is saved, read at once, and the answer does not contain the password

#### Scenario: Wrong password

- **WHEN** the mail server refuses the password
- **THEN** nothing is saved and the answer says that the password was refused, without repeating it

#### Scenario: With a token

- **WHEN** a token asks to connect or disconnect a mailbox
- **THEN** the server answers 403

#### Scenario: Nothing changes in the mailbox

- **WHEN** Read reads a mailbox
- **THEN** it sends no command that stores flags, moves, copies or deletes messages

### Requirement: Choosing the senders

In the mode `senders`, Read SHALL list who sent newsletters (messages with List-Id or List-Unsubscribe) to the folder
in the last 30 days, with how many a week and the last subject, and keep nothing of other mail. The person SHALL be
able to follow senders, each becoming a source of their own in a folder they choose, whose letters of the last 30 days
are read at once, and to refuse others. In the mode `folder`, every sender of the folder SHALL be followed unless
refused.

#### Scenario: Only newsletters are listed

- **WHEN** the folder holds a letter from a person and newsletters from two senders
- **THEN** the list names the two senders, and nothing of the person's letter is kept

#### Scenario: Follow

- **WHEN** the person follows a sender
- **THEN** its letters of the last 30 days become articles of a source in the chosen folder

### Requirement: Reading the mailbox

Read SHALL read each connected mailbox every 10 minutes and when asked, keep each new letter of a followed sender
once (by its Message-ID) as an article whose markup is cleaned like a fetched article's, and note on the mailbox and
its sources when it was read and what went wrong. Disconnecting SHALL forget the password and the senders and keep
what was read.

#### Scenario: A new letter

- **WHEN** a followed sender sends a new letter and the mailbox is read twice
- **THEN** the letter is one article

#### Scenario: Disconnect

- **WHEN** the person disconnects the mailbox
- **THEN** its password and senders are gone and the articles stay

### Requirement: At most 2,000 sources

A server SHALL follow at most 2,000 sources, ten times what Read is made for. Following one more SHALL be refused with
a message that says to unfollow some first; an import SHALL add what fits and say that the rest were not added.

#### Scenario: A list past the limit

- **WHEN** a list is imported while the server follows 1,999 sources
- **THEN** the first new feed is added, the rest are skipped, and the answer says why

### Requirement: When a source's articles are read whole

For each source a person SHALL choose when Read takes the whole text from the article's page: when an article is opened
or kept (the default), as soon as it arrives, or never. With "as soon as it arrives" the articles of the last 30 days
SHALL be read in the background, one at a time and with a pause between two of the same site. With "never" only the
person asking for one article SHALL read its page. The choice SHALL be on the API, the MCP server and the CLI, for one
source or many.

#### Scenario: As soon as it arrives

- **WHEN** a person chooses "as soon as it arrives" for a source and a new article comes
- **THEN** its whole text is there before they open it, and search finds it

#### Scenario: Never

- **WHEN** a person chooses "never" for a source and opens a cut article of it
- **THEN** its page is not fetched, and the article offers to read it

#### Scenario: An unknown choice

- **WHEN** an agent sets a source to "sometimes"
- **THEN** the answer is 400 and nothing changes

### Requirement: Sources through a proxy

The owner MAY name an HTTP, HTTPS or SOCKS5 proxy in `OTR_PROXY`. A person SHALL then choose, for one source or many at
once, whether it is read through the proxy or directly, in the app, on the API, the MCP server and the CLI; directly is the
default. The feed and the articles' pages of a source read through the proxy SHALL come through it. A source being added
that does not answer directly, or refuses, SHALL be tried through the proxy, and remember it; an image that does not load
directly SHALL be asked through it. Without a proxy the choice SHALL NOT be offered and every source is read directly.

#### Scenario: One source that refuses the server

- **WHEN** a person sets a failing source to go through the proxy
- **THEN** it is fetched again soon through the proxy, and the other sources are still read directly

#### Scenario: Adding a site that refuses the server

- **WHEN** a person adds a site that answers 403 directly and its feed through the proxy
- **THEN** the source is added and read through the proxy from then on

#### Scenario: No proxy on the server

- **WHEN** `OTR_PROXY` is not set and an agent asks to read a source through the proxy
- **THEN** the answer is 409 `no_proxy`

### Requirement: What a proxy may be asked

The AI, the mailbox, OpenTodo and watchers' addresses SHALL never be reached through the proxy. The server SHALL resolve
the name of each request and redirect before asking the proxy, and SHALL NOT ask it for a private, local or special
address, or for a name it cannot resolve; when the owner allows the local network, sources there SHALL be reached directly.
The proxy's password SHALL NOT appear in a log or an error. Proxies named in the environment for other programs SHALL be
ignored.

#### Scenario: A private address

- **WHEN** a feed read through the proxy redirects to a name with a private address and the owner did not allow the local
  network
- **THEN** it is refused and the proxy is not asked for it

#### Scenario: The proxy does not work

- **WHEN** the proxy does not answer, or refuses the name and password
- **THEN** the source says that the proxy in `OTR_PROXY` is the problem

#### Scenario: A wrong address

- **WHEN** `OTR_PROXY` is not the address of a proxy
- **THEN** the server does not start, and says so without repeating it

### Requirement: Finding the feed of a site

From the address a person typed, Read SHALL look for the feed of the site when the page does not name a working one: at the
address a known platform keeps it, behind the links that speak of a feed, at the usual addresses below the page, and in the
site's blog or news. It SHALL pass over feeds of comments and feeds without articles while there is another, and SHALL prefer
the page to a feed that the page does not name and that has been silent for a year. From a page that has articles of its own
it SHALL NOT take the feed of the whole site found by guessing. The search SHALL make at most 24 requests in 20 seconds after
the page itself, each with the rules of every request to a source, and SHALL stop at a site that answers 429. It SHALL NOT
disguise the server as a browser.

An account written as `@name@server` or `@name.bsky.social` SHALL be taken as the address of its page. For the first, the server
named SHALL be asked where that page is (WebFinger), and an answer that is not an https address SHALL be passed over. Neither SHALL be
read as a name to sign in with.

#### Scenario: A feed at a usual address

- **WHEN** a person types `example.com`, whose page names no feed and which has one at `/feed/`
- **THEN** the preview shows that feed

#### Scenario: A YouTube channel

- **WHEN** a person types the address of a YouTube channel
- **THEN** the preview shows the channel's videos

#### Scenario: A page refused to this server

- **WHEN** the site answers 403 to its page and 200 to `/feed/`
- **THEN** the preview shows that feed

#### Scenario: A section of a site

- **WHEN** a person types the address of a show, whose page has a list of episodes and no feed, on a site with a feed at `/feed/`
- **THEN** the preview shows the page's episodes, not the feed of the whole site

#### Scenario: An account by its name

- **WHEN** a person types `@name@example.com`, and example.com says that the page of the account is on social.example.com
- **THEN** the preview shows the account's posts from there

### Requirement: Following a page without a feed

When an address is a page that neither names nor links a feed, the preview SHALL show the articles of the list of links that
looks most like its articles, say that the page has no feed, and offer the other lists found on it. A person SHALL follow the
page by the list they choose, and SHALL be able to choose another later. Nothing SHALL be followed before the articles were
offered: following such a page without a list SHALL be refused with 422 `only_page`. A list is named by a path of tags and
classes; one that is not such a path, or selects nothing, SHALL be refused with 422 `no_list`. The page SHALL be reached as a
feed is, never at a private address unless the owner allowed the local network, without filling in a sign-in page and without
running its scripts. The same SHALL be on the API, the MCP server and the CLI, and an OPML export SHALL keep the list.

#### Scenario: A page with a list of news

- **WHEN** a person types the address of a page of news without a feed
- **THEN** they see its latest articles, with their dates when the page has them, and can follow it

#### Scenario: The wrong part

- **WHEN** the articles shown are the site's guides and not its news
- **THEN** the person chooses another part of the page, sees its articles, and follows that one

#### Scenario: A page with nothing to follow

- **WHEN** a page has no feed and no list of links that looks like articles
- **THEN** the answer is 422 `no_feed`, and the person reads what to try instead

#### Scenario: A feed only linked in the text

- **WHEN** a page does not name its feed in its head but links it at its foot
- **THEN** the feed is followed, not the page

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks to preview or follow a page
- **THEN** the answer is 401 and the page is not fetched

### Requirement: What a followed page brings

Each link not seen before in the list SHALL become one article, with the title, date and lines the page gives of it, whose
text is read from its own page like that of a cut feed. An article without a date SHALL have the day it was found, in the
page's order; when a page is first followed, at most ten without a date SHALL come in. A page SHALL be fetched every three
hours, or as often as the person's sources when that is less often, unless they chose for that page. When the page changes
shape, the list SHALL be found again by the articles already seen in it; when it cannot be, the source SHALL be among those
that do not work, with the reason, and SHALL bring nothing else in.

#### Scenario: Two new articles

- **WHEN** a followed page has two links that were not there before
- **THEN** two articles come in, and those already seen are not new again

#### Scenario: An archive of twenty years

- **WHEN** a person follows a page that lists 230 essays without dates
- **THEN** the ten at its top come in, and later only what is added

#### Scenario: The page is redesigned

- **WHEN** the same articles are on the page in another markup
- **THEN** the source goes on, and only what is new comes in

#### Scenario: The list is gone

- **WHEN** nothing on the page is known any more and the list is not where it was
- **THEN** the source says that its articles are no longer on the page, and the person can choose them again

### Requirement: Watching a page for changes

A person SHALL be able to follow a web page for what changes in it instead of for its articles, whether or not it has a feed: all
its text, the price it states for machines, or one piece of it, found by words the person writes. Before following, they SHALL see
each part with what it says now. A page with no feed and no list of articles SHALL be offered this at once. A page SHALL be followed
in one way at a time, and choosing another part SHALL start from what that part says now, bringing nothing in. A page without text
unless its scripts run SHALL be refused with 422 `no_text`, words that are not on it with 422 `no_words`. The page SHALL be reached
as any source is: never at a private address unless the owner allowed it, never signing in by a form, never running scripts. All of
it SHALL be on the API, the MCP server and the CLI, an OPML export SHALL keep the part, and it SHALL be closed on the public demo.

#### Scenario: A price

- **WHEN** a person looks at the page of a lamp whose shop states its price, and chooses to be told when it changes
- **THEN** they see "€49" as the price and the text of the page as the other choice, and follow the one they pick

#### Scenario: Sold out

- **WHEN** the person writes "sold out" and those words are on the page
- **THEN** the smallest piece of the page that has them is proposed, with what it says now

#### Scenario: Words that are not there

- **WHEN** the words are not on the page
- **THEN** the answer is 422 `no_words`, and the parts shown before stay

#### Scenario: Another part

- **WHEN** a person who watches the price chooses the whole page
- **THEN** nothing comes in until the page says something else

#### Scenario: On the demo

- **WHEN** somebody on the public demo asks to watch a page
- **THEN** the answer is 403 and the page is not fetched

### Requirement: What a change brings

Each time the watched part of a page says something else, one article SHALL come in, with the old words struck through and the new
ones underlined. Its title SHALL be the old text and the new when they are short, such as "€49 → €39". Its text SHALL be whole: it
is never replaced by the page. A change SHALL come in only when a second look, a moment later, says the same, so that what the page
writes anew at each request is no change; neither are lines that only moved. In a whole page, how long ago something was, when the
page was updated and how many times something was seen, rated or commented SHALL NOT count. When the part is gone, or almost all the
text is, it SHALL be told only if it is still so at the next look; when the same words are elsewhere on the page, the source SHALL
go on from there. The page SHALL be fetched as often as other pages, and SHALL NOT be called quiet or never read for not changing.

#### Scenario: A price goes down

- **WHEN** the price of a watched page goes from €49 to €39
- **THEN** an article "€49 → €39" comes in, once, and the person's devices are told if they asked for it

#### Scenario: Only noise

- **WHEN** a watched page now says "5 hours ago" and "1,377 views" in place of "3 minutes ago" and "1,204 views"
- **THEN** nothing comes in

#### Scenario: The site is down for an hour

- **WHEN** a watched page answers with a notice of works, and at the next look is as before
- **THEN** nothing comes in

### Requirement: Sources that want a name and a password

When a site answers that it wants a name and a password (HTTP Basic), previewing or following it SHALL be refused with 422
`login_wanted`, naming the address that asks, and the person SHALL be able to give them there. Read SHALL try them before
keeping them; those the site does not accept SHALL be refused with 422 `login_refused` and change nothing. A name and password
written in the address SHALL be taken out of it and treated the same. For a source followed already they SHALL be given,
replaced or forgotten on its own. All of it SHALL be in the app, on the API, the MCP server and the CLI, which never takes a
password as an argument, and SHALL be closed on the public demo.

#### Scenario: Adding a closed feed

- **WHEN** a person adds the address of a feed that wants a name and a password
- **THEN** they read which site asks, write them, see the preview, and follow it

#### Scenario: A wrong password

- **WHEN** the site does not accept the name and password
- **THEN** the person reads so, and nothing is followed or kept

#### Scenario: They stop working

- **WHEN** the site no longer accepts the name and password of a followed source
- **THEN** the source is among those not working and says that its site no longer accepts them, and its card takes new ones

#### Scenario: Signed out

- **WHEN** someone who is not signed in sets or forgets a source's name and password
- **THEN** the answer is 401 and nothing changes

### Requirement: Where a source's name and password go

A source's name and password SHALL be sent only to the site they were given for: the same host and port, and never over http
when that site is https. A redirect to another site, a feed that moved to one, and links, images or sound on other sites
SHALL NOT get them. The feed, its articles' pages, images and sound on that site SHALL. They SHALL be kept in the secrets
files, never in the database, and SHALL NOT appear in an answer, a log, an error or an OPML export, which SHALL say how many
sources have them. Unfollowing a source SHALL forget them.

#### Scenario: A redirect to another site

- **WHEN** a feed read with a name and a password redirects to another host
- **THEN** that host is asked without them

#### Scenario: Another source's article

- **WHEN** an article of one source shows an image on the site of a source with a password
- **THEN** the image is asked for without them

#### Scenario: Export

- **WHEN** a person exports their sources as OPML
- **THEN** the file holds no name or password, and says how many sources have them

### Requirement: Posts of Bluesky and Mastodon

For a feed of an account of Bluesky or Mastodon, Read SHALL ask the network for the account's posts and make its articles from them. The
posts that go on from one of the same person within a day SHALL be one article, under the first. A later one SHALL be an article of its
own that quotes the post it goes on from. A quoted post SHALL be shown inside, with who wrote it and a link. A post that its author or
the network covers with a warning SHALL be named by the warning and open only when asked, and its pictures SHALL NOT stand in lists.
Reposts and answers to others SHALL be left out. When the network does not answer, the articles SHALL be those of the feed, under the
same identities, and nothing older than the feed's own articles SHALL be added.

The page of a feed made on Bluesky SHALL be followed as a source, whose articles name their author.

#### Scenario: A thread

- **WHEN** an account writes three posts, each answering the one before, within an hour
- **THEN** Read has one article with the three texts, titled as the first

#### Scenario: The network does not answer

- **WHEN** Mastodon refuses the question and the account's feed still works
- **THEN** the source is fetched, with the posts as the feed gives them

### Requirement: Following whom an account follows

Read SHALL list the accounts that a public account of Bluesky or Mastodon follows, up to a thousand, saying which are followed already
and how many are of networks without a feed, and SHALL follow only those the person chose, or all when asked. When an account hides
whom it follows, Read SHALL say so. The import of sources SHALL also take the list of accounts that Mastodon and YouTube let a person
download. These routes SHALL be closed on the public demo.

#### Scenario: Choosing among them

- **WHEN** a person looks at their own Mastodon account in Add a source, asks whom it follows and picks two
- **THEN** the two are sources in the folder they gave, and the others are not

### Requirement: An address for newsletters

Read SHALL make, when asked, an address of the connected mailbox with a random part (`name+read-secret@domain`), one at
a time; making another, or ending it, SHALL end the one of before. Whoever writes to it SHALL be followed by itself in
the folder `Newsletter`, also when the letter has no List-Id or List-Unsubscribe, unless the person refused or stopped
following that sender.

#### Scenario: A letter to the address

- **WHEN** a sender never seen writes to the address
- **THEN** the sender becomes a source and the letter one of its articles

#### Scenario: Another address

- **WHEN** the person makes another address and a new sender writes to the one of before
- **THEN** the sender is not followed

#### Scenario: Stopped

- **WHEN** the person stops following a sender and it writes to the address again
- **THEN** it is not followed again

### Requirement: New sites from the web

A person SHALL write a subject and have the web searched for sites that write about it, with the search engine they set up
(see `settings`); without one nothing SHALL be searched, and the answer SHALL be 409 `no_engine`. Each site SHALL come with its name, its
address, what it says of itself, how much it writes, its latest articles and the sites that recommend it, and SHALL be shown as soon as it is
found. Only a site that can be followed and that wrote in the last four months SHALL be shown, never one the person follows or
refused, and at most 12. Nothing SHALL be followed by itself.
The search SHALL send the engine the subject and the language and nothing else about the person, and SHALL open the sites as any source:
no private address unless the owner allows it. The results of the engine SHALL not be stored. The same search SHALL be
in the API, over MCP and in `otr find`, and closed on the public demo.

#### Scenario: A subject

- **WHEN** a person with an engine searches "physics made simple"
- **THEN** sites about it appear one at a time, those that more pages recommend first in what is looked at, each with who recommends it

#### Scenario: Following one

- **WHEN** they press Follow on one
- **THEN** it is among their sources, and the row says so and leads to its articles

#### Scenario: Never again

- **WHEN** they put a site away
- **THEN** the row says that it will not be proposed again, with an Undo, and no later search proposes it

#### Scenario: Silent sites

- **WHEN** a recommended site has no feed, or wrote its last article a year ago
- **THEN** it is not shown

#### Scenario: The engine refuses

- **WHEN** the engine refuses the key, or the month's searches are finished
- **THEN** the answer says which of the two, and what was found before stays

#### Scenario: Signed out

- **WHEN** a request without a sign-in searches or refuses a site
- **THEN** the answer is 401

### Requirement: A subject where an address goes

Where Read asks for an address to follow, on the first screen and in Add a source, a person SHALL be able to write a subject
instead: the button SHALL say that it searches, and the search SHALL open in Explore. The public demo SHALL ask for an address alone.

#### Scenario: The first screen

- **WHEN** a person who follows nothing writes "astronomy" and presses Search
- **THEN** Explore opens and searches the web for sites about astronomy

### Requirement: The whole archive of a source

A person SHALL be able to ask for the whole archive of a source. It SHALL be off until asked for. In the background, the
reader SHALL then look for the older articles the site still gives: through the older pages of the feed, or else through
the site's map or its page of articles, reading each article from its own page. It SHALL ask a site for one page at a time,
with a pause of at least 5 seconds or the longer one the site asks, SHALL follow its `robots.txt` when it reads the site
beyond its feed, and SHALL wait as long as the site says when it answers that it is too much. Older articles SHALL come in
as read, SHALL NOT notify, count as new for a watcher or enter the five, and one without a date SHALL be left out. The
source's card SHALL say how many articles there are, since when, and whether older ones are still looked for. After too
many failures it SHALL stop and say why, and asking again SHALL go on from there. An agent MAY turn it on or off. On the
public demo it SHALL NOT be offered.

#### Scenario: A blog with older pages

- **WHEN** a person asks for the whole archive of a blog whose feed has 10 articles and older pages with 200 more
- **THEN** the 200 come in as read, the unread stay as they were, and the card says 210 articles and since when

#### Scenario: A feed without older pages

- **WHEN** the feed has no older pages and the site's map names 80 articles like those of the feed
- **THEN** each is read from its own page and comes in with its own date

#### Scenario: The site forbids it

- **WHEN** the site's `robots.txt` forbids those pages
- **THEN** they are not asked for

#### Scenario: The site fails

- **WHEN** the site answers with an error seven times in a row
- **THEN** the search stops, the card says why, and the person can go on from the same page

#### Scenario: A watcher and a source that notifies

- **WHEN** an older article has the words of a watcher, or its source notifies
- **THEN** nothing is notified and the watcher counts nothing new

#### Scenario: Turned off

- **WHEN** the person turns it off for a source with more than 500 articles
- **THEN** the app first says that only the newest 500 stay, with those opened or kept, and nothing older is asked for

#### Scenario: Not signed in, or the demo

- **WHEN** someone not signed in, or a visitor of the public demo, asks for an archive
- **THEN** the server refuses and asks the site for nothing

### Requirement: Whatever a person has in hand

Read SHALL take an address for what it means. The address of a video SHALL lead to the channel that published it; that of an article to the
feed of its site, never to the comments on it; that of a subscription in another reader to the feed inside it; that of any page of a project on
GitHub to its releases, and of a post on Reddit to its community. Addresses that begin with `feed:`, `podcast:` and their like, and `r/name`, SHALL work. Where a page
names several feeds, the one for that part of the site SHALL be preferred.

When an address is of a network that gives no feed to other apps, Read SHALL say so at once, 422 `closed_site` with the network's name, without asking the
site. When a feed that a page or a platform names answers that it cannot now (429 or a server error), the preview SHALL show the source and say so, and a person SHALL
be able to follow it: Read asks again later.

#### Scenario: A video

- **WHEN** a person pastes the address of a YouTube video, also a short one or `youtu.be`
- **THEN** the preview shows the channel's videos

#### Scenario: A link of another reader

- **WHEN** a person pastes `https://feedly.com/i/subscription/feed%2Fhttps%3A%2F%2Fexample.com%2Ffeed`
- **THEN** the preview shows the feed at example.com, and Feedly is not asked

#### Scenario: The comments on an article

- **WHEN** the page of an article names only the feed of its comments, and the site has a feed at `/feed/`
- **THEN** the preview shows the site's feed

#### Scenario: A closed network

- **WHEN** a person types the address of a profile on Instagram
- **THEN** they read that Instagram gives no feed to other apps, and no request reaches it

#### Scenario: A feed that does not answer now

- **WHEN** a page names a feed whose server answers 503
- **THEN** the preview names the source and says that its articles come later, and following it makes it a source

### Requirement: Many sources at once

A person SHALL paste several addresses, a text with links in it, or choose or drop a file, where one address goes: OPML, the lists of accounts of Mastodon and
YouTube, the bookmarks of a browser, or any text. Read SHALL look at up to 50 addresses, a few at a time, then at the next ones when asked, and show each as soon as it is known with
its name and how much it writes, or why it cannot be followed; the feeds of an OPML file SHALL be listed with their folders without asking the
sites. What is followed already SHALL be said and not ticked. Nothing SHALL be followed until the person says so, and then all that is ticked SHALL be followed
together. Only addresses a source may have SHALL be reached. The same SHALL be on the API, over MCP and in `otr`. On the public demo it SHALL
be closed.

#### Scenario: A list from a friend

- **WHEN** a person pastes a message with seven links, one of which is broken
- **THEN** six are shown ticked as they are found, the seventh says why not, and one press follows the six

#### Scenario: The file of another reader

- **WHEN** a person drops an OPML file with 200 feeds in folders on the field
- **THEN** the 200 are listed at once by folder, and those left ticked are followed in their folders

#### Scenario: Nothing in it

- **WHEN** the text has no address in it
- **THEN** the answer is 400 `no_addresses`

#### Scenario: Signed out

- **WHEN** a request without a sign-in looks at many addresses or follows them
- **THEN** the answer is 401 and no site is asked

### Requirement: A selection to start from

Where a source is added, and on the first screen, Read SHALL offer a few subjects, each with a selection of sources chosen by hand whose feeds work: those in the
person's language first, then those in English. Choosing a subject SHALL show its sources to tick, a few of them ticked, and one press SHALL follow them in a folder
with the subject's name, which the person can change. The selections SHALL be in the program: no site is asked before a source is followed. The same SHALL be on
the API, over MCP and in `otr`.

#### Scenario: Starting from nothing

- **WHEN** a person who follows nothing presses Science and then Follow
- **THEN** the ticked sources are followed in the folder Science

#### Scenario: Followed already

- **WHEN** a selection has a source the person follows
- **THEN** it says so and cannot be ticked

### Requirement: The fix of a care group

A source SHALL be in the care group noisy when the person has followed it for a week, it wrote at least 150 articles in 30 days, less than 10% of them were opened and
it has no less room in the five already; never comes before it. On the Sources page each group but loved SHALL offer what fixes all of its sources in one press: broken
ones are mended, noisy ones get less room in the five, and quiet and never ones are unfollowed once the person says so a second time.

To mend a source, Read SHALL fetch it again and, when that fails, look for its feed on its own site. A feed found on the same site that works SHALL
take the place of the old address, with everything the person had from the source; one on another site SHALL NOT. The answer SHALL say whether it works, moved, or still
does not. The same SHALL be on the API, over MCP and in `otr`.

#### Scenario: A feed that changed address

- **WHEN** a source's feed answers 404, its site names another feed, and the person mends it
- **THEN** the source is read from the new address, and its old articles, folder and weight are still there

#### Scenario: Another site

- **WHEN** the site of a broken source now leads to a different site
- **THEN** the source keeps its address and still does not work

#### Scenario: Too noisy

- **WHEN** a source wrote 300 articles in 30 days and the person opened 5
- **THEN** it is in the group noisy, and with less room in the five it is no longer

### Requirement: The order of the sources

With more than five sources, the Sources page SHALL order its list as the person chooses: by folder (at first), by how much each wrote in 30 days, by how little of it was
opened, by the longest silence, or by name.

#### Scenario: Who writes most

- **WHEN** the person orders the sources by how much they write
- **THEN** the one with the most articles in 30 days is first

### Requirement: Folders proposed for loose sources

For sources without a folder Read SHALL propose one of the person's folders when most of the articles close to theirs in meaning are in it, and nothing when no
folder stands out. The person SHALL see the proposals by folder, leave out what they do not want, and accept the rest in one press. Nothing SHALL be moved before. No text SHALL leave the
server for it, unless the owner chose an outside search model. The same SHALL be on the API, over MCP and in `otr`.

#### Scenario: A loose astronomy blog

- **WHEN** a source without a folder writes about what the sources of the folder Space write about
- **THEN** Space is proposed for it, and accepting moves it there

#### Scenario: Nothing close

- **WHEN** a source writes about what no folder has
- **THEN** no folder is proposed for it
