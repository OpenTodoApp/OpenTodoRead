## MODIFIED Requirements

### Requirement: Deciding before reading

A row in the list SHALL show what is needed to decide without opening it: source, time, minutes to read, when a
put-off article came back, how many other sources cover the same story, and the rule that collected it. A tap or
click on a row SHALL open the article beside the list. The decisions SHALL be the same ones, in the same order and with the same words, wherever an entry is shown: read (or heard), later, keep, skip, then one button for the rest. They SHALL always be in
sight, on every row, card and episode with a pointer, a finger or the keys, and on the page of the entry; the one that says where it
is SHALL be marked, and pressed again it SHALL take that back, but for what is kept, whose note, category and way out of the memory open there, without leaving the page. Skipping SHALL mark it read without opening it. Each decision SHALL take the article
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

#### Scenario: Kept, from a row

- **WHEN** a person presses the marked bookmark on a row of the library
- **THEN** its category, its note and the way out of the memory open beside it, and the library stays

