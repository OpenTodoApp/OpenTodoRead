## ADDED Requirements

### Requirement: Keeping an article

A signed-in person SHALL be able to keep an article they may see: a copy of its title, source name, address, safe
content and plain text that stays when the article or its source is gone. Keeping it again SHALL give the same kept
thing. A kept thing MAY be in a category and MAY have a note.

#### Scenario: Kept twice

- **WHEN** a person keeps an article, then keeps it again
- **THEN** there is one kept copy, and the article says it is kept

#### Scenario: Not there

- **WHEN** a person asks for a kept thing by an id that is not one
- **THEN** the server answers 404

### Requirement: Exporting the memory

A person SHALL export everything they kept, with its text, note, category, dates and every highlight with its note: as
one JSON file, or as Markdown files in a zip, one per thing, in folders by category, with front matter. The export
SHALL hold only their own memory, and SHALL be on the API, the MCP server (in pages) and the CLI.

#### Scenario: Markdown

- **WHEN** a person exports as Markdown a thing kept in "Tecnologia/Database" with a highlight and a note
- **THEN** the zip has `memory/Tecnologia/Database/<date> <title> (<id>).md` with the note, the highlight, its note and
  the text

#### Scenario: Signed out

- **WHEN** someone signed out asks for the export
- **THEN** the answer is 401

#### Scenario: An unknown format

- **WHEN** a person asks for the export as pdf
- **THEN** the answer is 400 and names json and markdown

#### Scenario: Nothing kept

- **WHEN** a person who kept nothing exports
- **THEN** the export is empty



## REMOVED Requirements

### Requirement: Keeping

**Reason**: It spoke of other people on the server.
**Migration**: Replaced by "Keeping an article".

### Requirement: Taking the memory away

**Reason**: It spoke of other people on the server.
**Migration**: Replaced by "Exporting the memory".
