## ADDED Requirements

### Requirement: The contents of a long text

An article of ten minutes or more whose text has three headings or more SHALL have its contents among the tools above it: in a menu on a
wide screen, in a sheet on a phone. They SHALL show the name of each heading, those of a part under it, the minutes each takes, and which
one the person is reading. Pressing one SHALL go there. With them, listening SHALL be with the other actions in the sheet. An episode, a
video, and the pages of a PDF SHALL not have them.

The names come from a file or a page anyone can write: they SHALL be shown as plain text, at most 120 characters each, 300 of them and
three levels deep, and SHALL lead only to a place in the same text.

#### Scenario: Another chapter

- **WHEN** a person in the second chapter of a book opens the contents and presses the fourth
- **THEN** the second was marked, and the text is at the start of the fourth, below the tools

#### Scenario: A short article

- **WHEN** an article of four minutes has five headings
- **THEN** it has no contents, and listening is above it as before

#### Scenario: A name made to deceive

- **WHEN** a heading of a book holds a link to another site, or thousands of characters
- **THEN** the contents show its words, cut, and pressing them goes to that heading
