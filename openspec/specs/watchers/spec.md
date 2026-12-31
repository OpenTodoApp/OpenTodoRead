# watchers Specification

## Purpose
Standing questions over what arrives: words or an entity, new until looked at, shown in Explore, and optionally told to an address of the owner.

## Requirements

### Requirement: Keeping watchers

A signed-in person SHALL be able to add, change and remove watchers. A watcher SHALL have a name and at
least one of: words to look for, written as a search is, and an entity. Words that only leave something out SHALL NOT be
enough. A watcher of filters alone is a view: it SHALL list what matches, and SHALL NOT say that anything is new.

#### Scenario: Adding one

- **WHEN** a person adds the watcher "SQLite" with the words "sqlite vec"
- **THEN** it is listed with the articles that mention both words

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for the watchers
- **THEN** the server answers 401 and lists nothing

#### Scenario: Nothing to look for

- **WHEN** a person adds a watcher with neither words nor an entity
- **THEN** the server refuses it with 400 and keeps nothing

#### Scenario: Leaving out

- **WHEN** a person adds a watcher with the words `apple -recipe`
- **THEN** it counts the new articles with "apple" and without "recipe"

#### Scenario: Only leaving out

- **WHEN** a person adds a watcher with the words `-recipe`
- **THEN** the server refuses it with 400 and keeps nothing

#### Scenario: Watchers made before

- **WHEN** a server is updated and has a watcher made before with quotes, dashes or colons in its words
- **THEN** it finds what it found

#### Scenario: A view

- **WHEN** a person keeps the search `kind:podcast minutes:<15`
- **THEN** it is in Explore as "Podcasts · Under 15 min" and never has a dot

### Requirement: What is new

Each watcher SHALL count the matching articles fetched since the person last looked at it, and list its matches newest
first. Looking at a watcher SHALL set that moment.

#### Scenario: Looking

- **WHEN** a watcher has 3 new matches and the person opens it
- **THEN** the 3 are listed and the watcher then counts 0 new

### Requirement: Watchers in the sidebar

The watchers SHALL be in Explore, and in the sidebar when pinned, each with a dot when it found new articles; opening one SHALL list what it
found, with a way to change or remove it. A search SHALL be kept as a watcher with one action, named, under the search field,
and Explore SHALL offer a new watcher. The address to tell SHALL NOT be offered on the public demo.

#### Scenario: A search kept

- **WHEN** a person searches "gopher" and chooses to watch it
- **THEN** a watcher "gopher" appears in Explore and its finds are listed

### Requirement: Notifying

A watcher MAY have an https address. When new matching articles arrive, the server SHALL send that address one POST
with the watcher's name and the new articles' titles and links, at most once every 5 minutes per watcher. The request
SHALL go only to that address, through the same guard as every outbound request (no private or local addresses unless
the owner allowed them). Every POST SHALL be signed as Standard Webhooks sign (`webhook-id`, `webhook-timestamp`,
`webhook-signature`) with a key of the server's, shown and renewed in the app only. On the public demo a watcher SHALL
NOT have an address.

#### Scenario: A match arrives

- **WHEN** an article matching a watcher with an address is fetched
- **THEN** within 5 minutes the address receives one POST naming the watcher and the article

#### Scenario: A private address

- **WHEN** a person gives `http://127.0.0.1/hook` on a server that does not allow private addresses
- **THEN** the server refuses the watcher with 400

#### Scenario: Checking where a call came from

- **WHEN** the address receives a POST
- **THEN** its `webhook-signature` is the HMAC-SHA256, with the key the app shows, of the id, the timestamp and the body

### Requirement: Watchers for agents

The watchers SHALL be listed, added, changed and read through the MCP server and the `otr` command, with the same rules.
An agent SHALL NOT set the address a watcher notifies: only the person does, in the app or the API. An agent MAY turn a
watcher's notifications on or off, since they reach only the devices the person allowed, and SHALL be told which those are.

#### Scenario: From an agent

- **WHEN** an agent calls `watch` with the words "OpenTodo release"
- **THEN** the person's watchers include it, and `watcher_news` lists its new matches

#### Scenario: An agent turns notifications on

- **WHEN** an agent calls `change_watcher` with `notify` true
- **THEN** the watcher notifies the devices the person allowed, and keeps its name, words and address

### Requirement: Notifications on the person's devices

A watcher SHALL be able to notify the devices the person allowed. This SHALL be off until turned
on for that watcher. Nothing but a watcher or a source SHALL notify, but for a test the person asks for. New matches of a watcher
SHALL make one notification, at most once every 5 minutes, with the watcher's name, the newest article's title and how
many more are new; it SHALL take the place of that watcher's previous one, quietly within an hour of it and as a new one
after that, where the browser can. Articles the person has already looked at
SHALL NOT be notified. A watcher that begins to tell, an address or devices, SHALL tell only what it finds from then on.
On the public demo a watcher SHALL NOT notify.

#### Scenario: Several finds

- **WHEN** a watcher that notifies finds 3 articles in one fetch
- **THEN** each allowed device gets one notification, with the title of one and "+2"

#### Scenario: Turned on for an old watcher

- **WHEN** a person turns notifications on for a watcher that found 40 articles before
- **THEN** none of the 40 is notified

#### Scenario: Already seen

- **WHEN** a watcher finds an article and the person opens the watcher before it notifies
- **THEN** no notification is sent

#### Scenario: Off

- **WHEN** a watcher without notifications finds an article
- **THEN** no device is notified

#### Scenario: The last one is still there from yesterday

- **WHEN** a watcher finds an article while its notification of yesterday is still in the device's list
- **THEN** the new one takes its place and is shown as new

### Requirement: Allowing a device

A person SHALL allow each device in the app, on that device, and SHALL be able to see the allowed devices, remove one, and
send a test to the one in use. Read SHALL say that a test arrived only when the browser has shown it; one that is refused
or does not arrive SHALL be tried once more at a new address of the browser, and then say which of the two it was. A device SHALL stop being notified when its sign-in ends or its browser no longer accepts
notifications. A token SHALL NOT allow or remove a device. Where notifications are turned on, Read SHALL say that they
pass through the browser maker's service and what that service sees. A browser that cannot be notified SHALL say why.
The server SHALL send only to the https address that the browser gave, through the same guard as every outbound request,
and what it sends SHALL be encrypted for that browser alone.

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for the devices or adds one
- **THEN** the server answers 401 and keeps nothing

#### Scenario: A private address

- **WHEN** a browser's address is `https://127.0.0.1/x` or is not https, on a server that does not allow private addresses
- **THEN** the server refuses the device with 400

#### Scenario: Signing out

- **WHEN** a person signs out on a device they had allowed
- **THEN** it is no longer notified

#### Scenario: A browser that is gone

- **WHEN** the push service answers that the device no longer exists
- **THEN** the device is removed

#### Scenario: A test that arrives

- **WHEN** the person sends a test and the browser shows it
- **THEN** Read says that it arrived, and where to look if the person saw nothing

#### Scenario: A test that is lost

- **WHEN** the push service takes a test and the browser does not get it within 10 seconds, twice
- **THEN** Read says that it did not reach the browser, not that it was sent

### Requirement: Opening what was found

Touching a watcher's notification SHALL open Read on what that watcher found, and touching a source's on its article, or on
the source when it stands for several, in the window already open if there is one.
Looking at a watcher SHALL take away its notification on that device.

#### Scenario: Read is closed

- **WHEN** a person touches the notification of the watcher "SQLite" with Read closed
- **THEN** Read opens on what "SQLite" found

#### Scenario: An article of a source

- **WHEN** a person touches the notification of an article
- **THEN** Read opens that article

### Requirement: Sources that notify

A person SHALL be able to have a source notify every new article to the devices they allowed. This SHALL be off until turned
on for that source, and SHALL tell only what arrives from then on. Each article SHALL make one notification, with the
source's name and the article's title; more than 3 that arrive together SHALL make one, with the newest title and how many
more. An article that is not among the unread, because a rule marked it read, a mute hides it or the person read it, SHALL
NOT be notified. An agent MAY turn a source's notifications on or off, as a watcher's. On the public demo a source SHALL
NOT notify.

#### Scenario: A new article

- **WHEN** a source that notifies brings 2 articles
- **THEN** each allowed device gets 2 notifications, one for each

#### Scenario: Many at once

- **WHEN** a source that notifies brings 12 articles in one fetch
- **THEN** each allowed device gets one, with the newest title and "+11"

#### Scenario: Turned on

- **WHEN** a person turns notifications on for a source with 40 articles, or for one just followed and not fetched yet
- **THEN** none of those already in its feed is notified

#### Scenario: A muted subject

- **WHEN** a source that notifies brings an article on a subject the person muted
- **THEN** no device is notified

#### Scenario: Signed out

- **WHEN** someone who is not signed in changes whether a source notifies
- **THEN** the server answers 401 and changes nothing

### Requirement: Watching the web

A watcher of words SHALL be able to look on the whole web too, off until the person turns it on, with the search engine they set up
(see `settings`). It SHALL make one search when turned on and then one every 8 hours, and at most 10 watchers SHALL look there. It
SHALL send the engine the words, the language and the age of the pages wanted, and nothing else about the person.

Of the pages the engine names, only one that is an article of the last 14 days with every word of the watcher SHALL come in, at most 10 a
search: never one without a date, one of a site the person follows or refused, or a page looked at before. It
SHALL be an article as any other, under the name of its site, and what the watcher tells SHALL include it. The pages SHALL be
opened as any source: no private address unless the owner allows it. The results of the engine SHALL NOT be stored.

An engine that refuses SHALL be said over the watcher's list. Words that the web cannot be asked for, such as `source:` or a filter,
SHALL be refused. Turning it off or removing the watcher SHALL take away what it alone found there and the person neither
opened nor kept. An agent MAY turn it on or off. It SHALL be closed on the public demo.

#### Scenario: A subject on the web

- **WHEN** a person has the watcher "James Webb" look on the web, and a site they do not follow wrote about it yesterday
- **THEN** that article is in the watcher's list under the name of that site, and a dot says that it is new

#### Scenario: Three times a day

- **WHEN** a watcher looked on the web 2 hours ago
- **THEN** no search is made, also after a restart of the server

#### Scenario: Not an answer

- **WHEN** the engine names an article of last year, one that lacks a word, and one without a date
- **THEN** none of them comes in, and they are not opened again at the next search

#### Scenario: No engine

- **WHEN** a person without a search engine turns it on
- **THEN** Read asks for one there and then, and the API answers 409 `no_engine`

#### Scenario: The searches are finished

- **WHEN** the engine says that the month's searches are finished
- **THEN** the watcher's list says so, with a way to change the engine

#### Scenario: Turned off

- **WHEN** the person turns it off after opening one of the five articles it found
- **THEN** the one they opened stays and the others go

#### Scenario: Signed out

- **WHEN** a request without a sign-in adds a watcher of the web
- **THEN** the answer is 401 and nothing is searched
