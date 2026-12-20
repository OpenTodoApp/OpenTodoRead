## MODIFIED Requirements

### Requirement: Deciding before reading

A row in the list SHALL show what is needed to decide without opening it: source, time, minutes to read, when a
put-off article came back, how many other sources cover the same story, and the rule that collected it. A tap or
click on a row SHALL open the article beside the list. The decisions (read now, later, into a collection, skip) SHALL
sit in a small bar of icons on the row that does not change its height: shown on hover or focus with a pointer and on
the row selected with the keys. Skipping SHALL mark it read without opening it. Each decision SHALL take the article
out of a list it no longer belongs to and SHALL be undoable for a few seconds. On a touch screen a row SHALL swipe
right for later and left to skip.

#### Scenario: Skipped without opening

- **WHEN** a person chooses skip in the bar of an unread article
- **THEN** it is read, leaves the unread list, and was never opened

#### Scenario: A row opens the article

- **WHEN** a person clicks the title of an article
- **THEN** the article opens beside the list, and the row keeps its height
