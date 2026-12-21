## MODIFIED Requirements

### Requirement: Deciding before reading

A row in the list SHALL show what is needed to decide without opening it: source, time, minutes to read, when a
put-off article came back, how many other sources cover the same story, and the rule that collected it. A tap or
click on a row SHALL open the article beside the list. The decisions (read now, later, into a collection, skip) SHALL
sit in a small bar of icons on the row that does not change its height: shown on hover or focus with a pointer and on
the row selected with the keys. Skipping SHALL mark it read without opening it. Each decision SHALL take the article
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

## ADDED Requirements

### Requirement: Deciding on the five

One of the five of today that is skipped or put off SHALL leave the page, and SHALL still be out of it when the page is
loaded again; undo SHALL bring it back. One that was read SHALL stay as a line that opens it again. Progress SHALL count
all of them; the end of the day SHALL count as read only those read. The choice of today SHALL say which articles were
skipped, on the API, the MCP server and the CLI.

#### Scenario: Skipping one of the five

- **WHEN** a person skips the second of the five
- **THEN** it folds away, four are left and progress says 1 of 5

#### Scenario: Opened again later

- **WHEN** a person skipped one of the five and opens Read again the same day
- **THEN** the skipped one is not on the page

### Requirement: Fetching ahead is not opening

An article the app fetches ahead, to read it offline, SHALL NOT count as opened by the person.

#### Scenario: The five on a phone

- **WHEN** the installed app loads the five and the person opens none
- **THEN** none counts as opened
