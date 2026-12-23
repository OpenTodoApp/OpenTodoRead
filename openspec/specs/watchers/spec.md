# watchers Specification

## Purpose
Standing questions over what arrives: words or an entity, counted as new until looked at, shown in the sidebar, and optionally told to an address of the owner.

## Requirements

### Requirement: Keeping watchers

A signed-in person SHALL be able to add, change and remove watchers. A watcher SHALL have a name and at
least one of: words to look for, written as a search is, and an entity. Words that only leave something out SHALL NOT be
enough.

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

### Requirement: What is new

Each watcher SHALL count the matching articles fetched since the person last looked at it, and list its matches newest
first. Looking at a watcher SHALL set that moment.

#### Scenario: Looking

- **WHEN** a watcher has 3 new matches and the person opens it
- **THEN** the 3 are listed and the watcher then counts 0 new

### Requirement: Watchers in the sidebar

The watchers SHALL be a group of the sidebar, each with its count of new articles; opening one SHALL list what it
found, with a way to change or remove it. A search SHALL be kept as a watcher with one action beside the search field,
and the sidebar group SHALL offer a new watcher. The address to tell SHALL NOT be offered on the public demo.

#### Scenario: A search kept

- **WHEN** a person searches "gopher" and chooses to watch it
- **THEN** a watcher "gopher" appears in the sidebar and its finds are listed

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

The watchers SHALL be listed, added and read through the MCP server and the `otr` command, with the same rules. An
agent SHALL NOT set the address a watcher notifies: only the person does, in the app or the API.

#### Scenario: From an agent

- **WHEN** an agent calls `watch` with the words "OpenTodo release"
- **THEN** the person's watchers include it, and `watcher_news` lists its new matches
