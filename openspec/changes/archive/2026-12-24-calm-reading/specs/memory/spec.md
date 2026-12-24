## ADDED Requirements

### Requirement: Highlights given back

Today SHALL show one of the person's highlights, with its note, when it was made and what it is from, a way to read that
again and a way to another. The highlights offered SHALL be the same all day and others the next, those older than a week
first. The API, MCP and `otr` SHALL give them too. With no highlight Today SHALL show nothing in their place.

#### Scenario: An old highlight

- **WHEN** a person who highlighted a sentence in March opens Read in December
- **THEN** that sentence may be on Today, with "You highlighted it in March" and the title it is from

#### Scenario: Too many asked for

- **WHEN** a script asks for a hundred highlights at once
- **THEN** the answer is 400

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for the highlights of the day
- **THEN** the answer is 401

### Requirement: A note beside its words

The note on a highlight SHALL be in sight while reading, in the article and in its kept copy: in the margin level with
the words where the page has room, else under their paragraph. Choosing it SHALL open it to change. It SHALL not become
part of the text that is highlighted, copied or heard.

#### Scenario: Two notes on one line

- **WHEN** two highlights on the same line have a note each, on a wide screen
- **THEN** both are in the margin, one under the other

#### Scenario: On a phone

- **WHEN** a person opens an article with a note on a phone
- **THEN** the note is under the paragraph that holds its words
