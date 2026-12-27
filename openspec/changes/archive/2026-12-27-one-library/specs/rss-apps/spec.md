## MODIFIED Requirements

### Requirement: Changing things from another RSS app

Marking read and unread, starring, labels, and following, renaming, moving and unfollowing sources SHALL change the same
things as in Read. A star SHALL keep the article in the memory. Taking it off SHALL forget it only when the person wrote
nothing on it, highlighted nothing and did not choose its place. A label SHALL be a collection, unless
a folder has that name. Folders SHALL be renamed and removed from an app; collections SHALL NOT.

#### Scenario: A star

- **WHEN** a person stars an article in the app
- **THEN** it is in Read's memory, whole

#### Scenario: A star taken off something annotated

- **WHEN** a person takes the star off an article with a highlight or a note
- **THEN** it stays in the memory, and is starred again when the app next asks

#### Scenario: A collection renamed from the app

- **WHEN** an app asks to rename or remove a collection
- **THEN** the answer is 400 and nothing changes
