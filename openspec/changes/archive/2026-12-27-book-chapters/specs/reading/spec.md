## MODIFIED Requirements

### Requirement: The contents of a long text

An article of ten minutes or more with three chapters or more SHALL have its contents among the tools above it: in a menu on a
wide screen, in a sheet on a phone. The chapters SHALL be those an EPUB lists itself, when three or more of them lead to a place in its
text, and the headings of the text otherwise. The contents SHALL show the name of each, those of a part under it, the minutes each takes, and which
one the person is reading. Pressing one SHALL go there. With them, listening SHALL be with the other actions in the sheet. An episode, a
video, and the pages of a PDF SHALL not have them.

The names come from a file or a page anyone can write: they SHALL be shown as plain text, at most 120 characters each, 300 of them and
three levels deep, and SHALL lead only to a place in the same text. An entry of a book's list that leads anywhere else SHALL be left out.

#### Scenario: Another chapter

- **WHEN** a person in the second chapter of a book opens the contents and presses the fourth
- **THEN** the second was marked, and the text is at the start of the fourth, below the tools

#### Scenario: A book without headings

- **WHEN** a person opens an EPUB that lists twenty chapters and marks none of them as a heading
- **THEN** its contents are those twenty, and pressing one goes to where the book says it starts

#### Scenario: A book that lists nothing of use

- **WHEN** an EPUB has no list of chapters, or one that leads to pages it does not have, and its text has three headings
- **THEN** its contents are the headings

#### Scenario: A short article

- **WHEN** an article of four minutes has five headings
- **THEN** it has no contents, and listening is above it as before

#### Scenario: A name made to deceive

- **WHEN** a heading of a book holds a link to another site, or thousands of characters
- **THEN** the contents show its words, cut, and pressing them goes to that heading

#### Scenario: A list made to deceive

- **WHEN** the list of a book has an entry that leads to a web site or to a script
- **THEN** that entry is not in the contents
