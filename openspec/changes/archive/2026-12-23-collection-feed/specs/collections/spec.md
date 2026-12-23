## ADDED Requirements

### Requirement: Sharing a collection as a feed

A person SHALL be able to share a collection as an Atom feed at an address that cannot be guessed, on the app, the API,
MCP and the CLI. No collection SHALL be shared until they turn it on for that one. Whoever has the address SHALL read
the feed without signing in, and nothing else. The feed SHALL hold the last 50 articles put in the collection, the last first, by the
person, a rule or the AI. Sharing a temporary collection SHALL make it the person's, and a shared collection SHALL stay
listed when it is empty.

#### Scenario: Off by default

- **WHEN** a person has collections and shared none
- **THEN** none has an address, and no address answers with a feed

#### Scenario: Read elsewhere

- **WHEN** a person shares "Weekend" and gives its address to another feed reader
- **THEN** the reader gets the articles of "Weekend" without signing in, and a new one once it is put there

#### Scenario: An old article

- **WHEN** a person puts an article of last year in a shared collection
- **THEN** it is the first of the feed

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks which address a collection has, or to share one
- **THEN** they are asked to sign in

#### Scenario: No such collection

- **WHEN** a person shares a name that no article and no rule uses
- **THEN** they are told that there is no such collection, and nothing is shared

### Requirement: A shared feed ends when the person says

Turning a feed off SHALL end its address at once, and making a new address SHALL end the old one. Turning it on again
SHALL give another address. An address that ended SHALL answer as one that never was.

#### Scenario: Turned off

- **WHEN** a person turns off the feed of a collection
- **THEN** the next request to its address finds nothing

#### Scenario: A new address

- **WHEN** a person makes a new address
- **THEN** the new one answers with the feed, and the old one finds nothing

### Requirement: What a shared feed carries

A shared feed SHALL carry each article's title, source, author, date, link and at most 200 characters of its text, unless the
person chooses whole articles for that collection. It SHALL never carry newsletters from the person's mailbox, the address
of a podcast's audio, the names the person gave their sources, their notes and highlights, AI summaries, or what
they read. It SHALL ask search engines not to list it.

#### Scenario: An excerpt

- **WHEN** a person shares a collection and chooses nothing else
- **THEN** each article has a link to where it was published and only the start of its text

#### Scenario: Whole articles

- **WHEN** a person chooses whole articles
- **THEN** the feed has their whole text as Read shows it, with images from where they were published

#### Scenario: A newsletter in the collection

- **WHEN** a shared collection holds a newsletter read from the mailbox
- **THEN** the feed does not have it

### Requirement: The demo shares nothing

On the public demo no collection SHALL be shared, and no address SHALL answer with a feed.

#### Scenario: On the demo

- **WHEN** a visitor of the demo asks to share a collection
- **THEN** they are told that it is switched off there
