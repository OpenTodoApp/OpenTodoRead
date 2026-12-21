## ADDED Requirements

### Requirement: Taking the memory away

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

#### Scenario: Someone else's memory

- **WHEN** a person who kept nothing exports
- **THEN** the export is empty, whatever others kept
