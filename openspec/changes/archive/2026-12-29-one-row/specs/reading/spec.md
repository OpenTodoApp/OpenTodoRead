## MODIFIED Requirements

### Requirement: Where an article is

Every article SHALL be in one state: new (never opened), later (put off), started (opened, and neither at its end nor
said to be read), read, or skipped (marked read and never opened). In the library an article SHALL say its state in words where no lit
button nor the day over it says it already, and to a screen reader always; once read, at the top of its own page, with the day it was read or skipped. The decisions beside it SHALL move it: to read, read, never
opened, skipped, and kept or not. Moving it SHALL be undoable for a few seconds. In the library a moved article SHALL stay in its
row with its new state until the person goes elsewhere. The API, MCP and `otr` SHALL say the state and change it.

#### Scenario: Opened and left

- **WHEN** a person opens an article, reads two paragraphs and goes back
- **THEN** it is started, and is under To read in the library

#### Scenario: Opened after it was skipped

- **WHEN** a person opens an article they skipped, or marked read with many others, and goes back
- **THEN** it is started, as one opened for the first time

#### Scenario: Read elsewhere

- **WHEN** a person says that an article they never opened is read
- **THEN** it is read, and not skipped

#### Scenario: Moved in the library

- **WHEN** a person moves an article of To read to Read there
- **THEN** its row stays where it is and says that it was read today, and Undo gives it back its state

#### Scenario: As if never opened

- **WHEN** a person says that a started article was never opened
- **THEN** it is unread, has no place to go on from, and is no longer among the recent ones

#### Scenario: Not a state

- **WHEN** a script gives an article a state that is not one, or a state to an article that is not there
- **THEN** the answer is 400, or 404, and nothing changes

#### Scenario: Signed out

- **WHEN** someone who is not signed in changes the state of an article
- **THEN** the answer is 401

