## ADDED Requirements

### Requirement: Sharing a page

A person SHALL share a page of something kept, at an address that cannot be guessed, that whoever has it reads without signing in.
The page SHALL have the title, the source, the author, the link, the note, and the highlights with their notes, as they are when it is
read, and SHALL NOT have the text, the category, the person's name, or anything that runs or loads. It SHALL ask search engines not
to list it. The person SHALL see that it is shared, give it another address, which ends the old one, and end it at once. Forgetting
the thing SHALL end its page. The public demo SHALL NOT share pages.

#### Scenario: Sharing

- **WHEN** a person shares a page of an article with a highlight and a note
- **THEN** whoever opens the address reads the title, the highlight and the note, and no other word of the article

#### Scenario: Ending

- **WHEN** the person ends the page, or asks for a new address
- **THEN** the old address answers 404, as one that never was

### Requirement: A highlight elsewhere

A person SHALL copy the highlights and notes of something kept as Markdown, and make a picture of a highlight with where it is
from, in the colours of their theme. The picture SHALL be made on the device.

#### Scenario: A picture

- **WHEN** a person chooses a picture of a highlight
- **THEN** they see it, with the title and the source, and can save it

## MODIFIED Requirements

### Requirement: Exporting the memory

A person SHALL export everything they kept, with its text, note, category, dates and every highlight with its note: as
one JSON file, or as Markdown files in a zip, one per thing, in folders by category, with front matter. The export
SHALL hold only their own memory, and SHALL be on the API, the MCP server (in pages), the CLI and
in the app's settings. An export SHALL give a cursor; one asked with it SHALL hold only what was kept, changed, placed, noted or
highlighted after it, and say what is no longer kept. The CLI SHALL keep a folder of Markdown files up to date that way, and SHALL
NOT write over nor remove a file the person changed there.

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

#### Scenario: Searching

- **WHEN** a person writes "heat" on the first page
- **THEN** what they kept about it takes the place of the highlights and the shelves, and clearing the field gives them back

#### Scenario: Nothing kept

- **WHEN** a person who kept nothing exports
- **THEN** the export is empty

#### Scenario: Only what changed

- **WHEN** a person exports with the cursor of the last export, after highlighting words in one thing and forgetting another
- **THEN** only the first is in the export, and the id of the second is among those gone

#### Scenario: A file changed by hand

- **WHEN** a person changed a file in the folder and what it holds changed in Read too
- **THEN** the file is left as it is and named
