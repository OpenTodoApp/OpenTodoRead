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
