# reading Specification

## Purpose
Reading articles: the list, the article, read and saved, and moving through them by keyboard.

## Requirements

### Requirement: Reading what is unread, saved or all

A person SHALL list items of everything they follow, of a folder or of one source, newest first, 50 at a time, as
unread, all or saved, and SHALL see only items of sources they follow or items they saved.

#### Scenario: Someone else's source

- **WHEN** a person asks for an item of a source only another person follows
- **THEN** the answer is 404

#### Scenario: Unfollowing keeps what was saved

- **WHEN** a person unfollows a source with a saved item
- **THEN** the item is still under Saved

### Requirement: Marking

Opening an item SHALL mark it read. A person SHALL mark it unread, save it, and mark all read what the list shows up
to its newest item, so that an item that arrives meanwhile stays unread.

#### Scenario: Keyboard

- **WHEN** a person presses j, k, m, s or v
- **THEN** the next or previous item opens, the open one is marked read or unread, saved, or opened at its source

### Requirement: One layout for a phone and a computer

At 1280 px sources, list and article SHALL be side by side; at 390 px the list SHALL be shown with the sources in a
drawer the logo opens, and an article SHALL replace it with a Back button.

#### Scenario: A phone

- **WHEN** a person opens an article at 390 px and selects Back
- **THEN** the list is shown again where it was

### Requirement: Deciding before reading

A tap on an article in the list SHALL open it in place, without opening the article, with the start of its text and
four decisions: read now, later, into a collection, and skip. Only reading it SHALL open the article. Skipping SHALL
mark it read without opening it. Each decision SHALL take the article out of a list it no longer belongs to and SHALL
be undoable for a few seconds. On a touch screen a row SHALL swipe right for later and left to skip.

#### Scenario: Skipped without opening

- **WHEN** a person taps an unread article and chooses skip
- **THEN** it is read, leaves the unread list, and was never opened

### Requirement: Reading later

A person SHALL put an article off until a time within a year, or until they have time. While put off and unread it
SHALL NOT be among the unread, nor be marked read by "mark all read"; once its time comes it SHALL be among the unread
again. Every unread article put off SHALL be listed under Later until it is read or taken back.

#### Scenario: Back tonight

- **WHEN** a person puts an article off until 19:00
- **THEN** it leaves the unread and is under Later, and from 19:00 it is among the unread again

#### Scenario: When there is time

- **WHEN** a person puts an article off until they have time
- **THEN** it stays under Later, and not among the unread, until it is read or taken back
