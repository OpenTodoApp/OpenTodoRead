## MODIFIED Requirements

### Requirement: Keeping an article

A signed-in person SHALL be able to keep an article they may see: a copy of its title, source name, address, safe
content and plain text that stays when the article or its source is gone. Keeping it again SHALL give the same kept
thing. A kept thing MAY be in a category and MAY have a note.

Keeping SHALL never leave the article. Once it is kept, its bookmark SHALL open over the article what the memory holds
of it: its note, its category, its routes and adding it to one, its highlights, sharing them and taking it out.

A kept article SHALL have one page, the article's own: opened from the memory, a route, the galaxy or a cited source, it SHALL
open there with everything that can be done, and Back SHALL be where it was opened from, as it was. What is kept
without an article, such as a web page or a book, SHALL have a page in the memory; so SHALL an article that cannot be read now.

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

- **WHEN** a person searches the memory and opens an article found there
- **THEN** its own page opens with all of its actions, and Back is on what was found

#### Scenario: A web page kept by its address

- **WHEN** a person opens a web page they kept, which is no article of their sources
- **THEN** its page in the memory opens beside the list

#### Scenario: Not there

- **WHEN** a person asks for a kept thing by an id that is not one
- **THEN** the server answers 404
