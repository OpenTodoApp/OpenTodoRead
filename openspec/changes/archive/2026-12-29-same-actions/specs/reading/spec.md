## MODIFIED Requirements

### Requirement: Deciding before reading

A row in the list SHALL show what is needed to decide without opening it: source, time, minutes to read, when a
put-off article came back, how many other sources cover the same story, and the rule that collected it. A tap or
click on a row SHALL open the article beside the list. The decisions SHALL be the same ones, in the same order and with the same words, wherever an entry is shown: read (or heard), later, keep, skip, then one button for the rest. They SHALL always be in
sight, on every row, card and episode with a pointer, a finger or the keys, and on the page of the entry; the one that says where it
is SHALL be marked, and pressed again it SHALL take that back, but for what is kept, which opens where it is kept. Skipping SHALL mark it read without opening it. Each decision SHALL take the article
out of a list it no longer belongs to, also when the article was opened before, and SHALL be undoable for a few
seconds. On a touch screen a row SHALL swipe
right for later and left to skip.

#### Scenario: Skipped without opening

- **WHEN** a person chooses skip in the bar of an unread article
- **THEN** it is read, leaves the unread list, and was never opened

#### Scenario: A row opens the article

- **WHEN** a person clicks the title of an article
- **THEN** the article opens beside the list, and the row keeps its height

#### Scenario: Skipped after opening

- **WHEN** a person opens an article from the unread list, goes back and skips it
- **THEN** it leaves the list

#### Scenario: The same everywhere

- **WHEN** a person looks at an article in a list, on Today, in Explore, in the library, and at an episode among the podcasts
- **THEN** each shows read, later, keep and skip in that order, without pointing at it

#### Scenario: Read, and taken back

- **WHEN** a person presses read on a row, then again on the same article in the library
- **THEN** it is read, then as if never opened, and each can be undone for a few seconds

### Requirement: One card for an article

An article SHALL have the same card in every list and among similar articles; Today has its own: its source, how long it takes to
read, why it is here in a word or two when there is a reason, and its title; no text of the article. The decisions SHALL be at the
end of a wide row and under the title of a narrow one, without covering its text, and resting on
the reason SHALL tell the whole of it. The button after them, and a held finger, SHALL open a sheet with every reason, the same
decisions by name, a collection and the thumbs.

#### Scenario: A reason in a word

- **WHEN** an article was chosen because the person opens most of what its source writes
- **THEN** its card says "Most read", and resting on it says how many in ten of which source

#### Scenario: On a phone

- **WHEN** a person taps the dots of a card
- **THEN** a sheet lists why the article is here and what can be done with it, and a decision closes it

### Requirement: Where an article is

Every article SHALL be in one state: new (never opened), later (put off), started (opened, and neither at its end nor
said to be read), read, or skipped (marked read and never opened). An article SHALL say its state in words in the library, and once read
at the top of its own page, with the day it was read or skipped. The decisions beside it SHALL move it: to read, read, never
opened, skipped, and kept or not. Moving it SHALL be undoable for a few seconds. In the library a moved article SHALL stay in its
row with its new words until the person goes elsewhere. The API, MCP and `otr` SHALL say the state and change it.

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
