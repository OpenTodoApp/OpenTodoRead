## ADDED Requirements

### Requirement: One way to file

Collections SHALL be the one way a person files articles and what they keep. A collection SHALL hold the articles put in it, what is kept in
it, and what is in the collections below it, whose names begin with its own and "/". An article MAY be in many; what is no article of a
source, such as a web page or a book, SHALL be in one at most. Lists, searches, counts, changes to many articles, the API, MCP and the CLI
SHALL say the same of a collection. Taking something out of a collection SHALL take it out of those below it, and SHALL keep it if it is kept.
Nothing filed before in a category or a collection SHALL be moved or lost.

#### Scenario: What was a category

- **WHEN** a person kept an article in the category "Home/Garden" and opens the collection "Home"
- **THEN** the article is there, with every action an article has

#### Scenario: The same name

- **WHEN** a person had a collection and a category called "Databases"
- **THEN** there is one collection "Databases", with what both had

#### Scenario: Taken out and back

- **WHEN** a person takes two articles out of "Home", one of them kept in "Home/Garden", and takes that back
- **THEN** each is where it was

### Requirement: The page of a collection

A collection SHALL have one page, with the web pages and the books in it, the last few until the rest is asked for, then its articles as in any list. It SHALL lead to the collection it
is in and to those in it. The person SHALL be able to go back over the highlights of what is kept in it.

#### Scenario: Inside another

- **WHEN** a person opens "City › Transport"
- **THEN** its page leads to City, and City's leads to Transport

#### Scenario: A book

- **WHEN** a collection holds a book and no article
- **THEN** its page lists the book, and does not say that it is empty

## MODIFIED Requirements

### Requirement: Sharing a collection as a feed

A person SHALL be able to share a collection as an Atom feed at an address that cannot be guessed, on the app, the API,
MCP and the CLI. No collection SHALL be shared until they turn it on for that one. Whoever has the address SHALL read
the feed without signing in, and nothing else. The feed SHALL hold the last 50 articles put in the collection, kept in it or in those below it, the last first, by the
person, a rule or the AI. A feed shared when what is kept was not in collections SHALL go on with only the articles put in the collection
itself, until the person shares it anew. Sharing a temporary collection SHALL make it the person's, and a shared collection SHALL stay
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

#### Scenario: Shared before

- **WHEN** a person shared the collection "Home" while they had a category "Home", and Read is updated
- **THEN** the feed does not have the articles kept there
