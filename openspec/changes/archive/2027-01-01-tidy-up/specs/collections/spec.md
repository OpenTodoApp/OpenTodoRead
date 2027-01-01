## ADDED Requirements

### Requirement: Tidying what was never filed

The app SHALL have a page with every article and every other thing that is kept or put off and is in no collection. Those alike SHALL be in groups: with a
collection of the person when it holds things like them, or else as a new one, whose name the person can change. The person SHALL leave out of
a group what does not belong, file a group with one press or all of them, file one in another collection, and take it back. What resembles nothing SHALL be
listed apart, to be chosen and filed by hand. Nothing SHALL be filed without the person, and no AI SHALL be asked. The API, MCP and the CLI SHALL give the
same groups.

#### Scenario: One press

- **WHEN** a person put off three articles on space and has a collection with others on it
- **THEN** the three are under that collection, and one press puts them there

#### Scenario: A new one

- **WHEN** several things are alike and no collection holds their like
- **THEN** they are a group with a name for a new collection, or a place to write it

#### Scenario: Taken back

- **WHEN** a person files every group and then undoes it
- **THEN** all of it is unfiled again and back on the page

#### Scenario: Nothing to do

- **WHEN** all that is kept or put off is in a collection
- **THEN** the page says so

### Requirement: The likely collections first

Wherever a person chooses a collection for something, those that hold things like it SHALL come first, marked, and what is written in the field SHALL leave
only those with it in their name, whatever the capitals and the accents. A suggestion that comes late SHALL NOT move the list. The arrows
SHALL go through the list from the field.

#### Scenario: Filing from the keyboard

- **WHEN** a person on an article presses `c`, writes "spa" and presses the down arrow and Enter
- **THEN** the article is in "Science/Space"

### Requirement: Many kept things at once

A person SHALL be able to choose many kept things in a list, or all of it, put them in a collection or take them out of one, and take them out of the
memory after a question. One undo SHALL give each back its collections, its note, its highlights and its text.

#### Scenario: Taken out and back

- **WHEN** a person takes ten things out of the memory and undoes it
- **THEN** the ten are kept as before, with their notes, highlights and collections
