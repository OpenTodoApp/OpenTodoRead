## MODIFIED Requirements

### Requirement: Keeping an article

A signed-in person SHALL be able to keep an article they may see: a copy of its title, source name, address, safe
content and plain text that stays when the article or its source is gone. Keeping it again SHALL give the same kept
thing. A kept thing MAY be in a category and MAY have a note.

Keeping SHALL never leave the article. Once it is kept, its bookmark SHALL open over the article what the memory holds
of it: its note, its category, adding it to a route, sharing its highlights and taking it out. An article read in the memory
SHALL have a way to its page in the reader, with everything that can be done there.

#### Scenario: Kept twice

- **WHEN** a person keeps an article, then keeps it again
- **THEN** there is one kept copy, and the article says it is kept

#### Scenario: Kept while reading

- **WHEN** a person reading an article presses Kept, writes a note and closes the menu
- **THEN** the note is saved, and they are where they were in the article, with all of its actions

#### Scenario: Taken out while reading

- **WHEN** a person takes the article out of the memory from there
- **THEN** the article stays open and can be kept again

#### Scenario: From the memory to the article

- **WHEN** a person reading a kept article in the memory chooses "Open the article"
- **THEN** its page in the reader opens, and Back is on the memory

#### Scenario: Not there

- **WHEN** a person asks for a kept thing by an id that is not one
- **THEN** the server answers 404
