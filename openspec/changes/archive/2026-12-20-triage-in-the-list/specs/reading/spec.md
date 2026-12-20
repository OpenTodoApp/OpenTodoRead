## ADDED Requirements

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
