## ADDED Requirements

### Requirement: Putting an article in collections

From its card and at its end, a person SHALL put an article in a collection, in a new one, and take it out. The card's menu SHALL
show every collection with a tick on those the article is in, and SHALL stay open for another. Adding a new one SHALL need no
key of the keyboard: a button does it. A name SHALL have 1 to 40 characters, whatever the letters; one that differs from a
collection only in capitals SHALL be that collection. When a change is not saved, the page SHALL go back to what it was and say why.

#### Scenario: A new one on a phone

- **WHEN** a person writes "Weekend" in the sheet of a card and presses Add
- **THEN** the article is in "Weekend", which shows in the menu with a tick

#### Scenario: Out of one

- **WHEN** a person presses a collection with a tick
- **THEN** the article leaves it, and the tick goes

#### Scenario: Accents

- **WHEN** a person names a collection with 40 accented letters
- **THEN** it is saved

#### Scenario: Other capitals

- **WHEN** there is "Weekend" and a person writes "weekend"
- **THEN** the article goes in "Weekend", and no other collection is made

#### Scenario: Not saved

- **WHEN** the server refuses a change
- **THEN** the article shows the collections it had, and the page says what the server answered

#### Scenario: Signed out

- **WHEN** someone who is not signed in puts an article in a collection
- **THEN** the answer is 401
