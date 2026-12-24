## MODIFIED Requirements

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
