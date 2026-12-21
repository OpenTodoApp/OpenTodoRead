## MODIFIED Requirements

### Requirement: Keeping watchers

A signed-in person SHALL be able to add, change and remove watchers. A watcher SHALL have a name and at
least one of: words to look for, an entity.

#### Scenario: Adding one

- **WHEN** a person adds the watcher "SQLite" with the words "sqlite vec"
- **THEN** it is listed with the articles that mention both words

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for the watchers
- **THEN** the server answers 401 and lists nothing

#### Scenario: Nothing to look for

- **WHEN** a person adds a watcher with neither words nor an entity
- **THEN** the server refuses it with 400 and keeps nothing
