## ADDED Requirements

### Requirement: Keeping watchers

A signed-in person SHALL be able to add, change and remove watchers of their own. A watcher SHALL have a name and at
least one of: words to look for, an entity. Another person's watchers SHALL NOT be visible or changeable.

#### Scenario: Adding one

- **WHEN** a person adds the watcher "SQLite" with the words "sqlite vec"
- **THEN** it is listed with the articles that mention both words

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for the watchers
- **THEN** the server answers 401 and lists nothing

#### Scenario: Nothing to look for

- **WHEN** a person adds a watcher with neither words nor an entity
- **THEN** the server refuses it with 400 and keeps nothing

### Requirement: What is new

Each watcher SHALL count the matching articles fetched since the person last looked at it, and list its matches newest
first. Looking at a watcher SHALL set that moment.

#### Scenario: Looking

- **WHEN** a watcher has 3 new matches and the person opens it
- **THEN** the 3 are listed and the watcher then counts 0 new

### Requirement: Notifying

A watcher MAY have an https address. When new matching articles arrive, the server SHALL send that address one POST
with the watcher's name and the new articles' titles and links, at most once every 5 minutes per watcher. The request
SHALL go only to that address, through the same guard as every outbound request (no private or local addresses unless
the owner allowed them). On the public demo a watcher SHALL NOT have an address.

#### Scenario: A match arrives

- **WHEN** an article matching a watcher with an address is fetched
- **THEN** within 5 minutes the address receives one POST naming the watcher and the article

#### Scenario: A private address

- **WHEN** a person gives `http://127.0.0.1/hook` on a server that does not allow private addresses
- **THEN** the server refuses the watcher with 400

### Requirement: Watchers for agents

The watchers SHALL be listed, added and read through the MCP server and the `otr` command, with the same rules. An
agent SHALL NOT set the address a watcher notifies: only the person does, in the app or the API.

#### Scenario: From an agent

- **WHEN** an agent calls `watch` with the words "OpenTodo release"
- **THEN** the person's watchers include it, and `watcher_news` lists its new matches
