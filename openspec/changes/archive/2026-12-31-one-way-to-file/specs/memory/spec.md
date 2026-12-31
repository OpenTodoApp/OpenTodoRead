## MODIFIED Requirements

### Requirement: Categories

The category of something kept SHALL be the collection it was kept in: a path of up to 4 levels separated by "/", cleaned of extra spaces.
The collections that hold something kept SHALL be listed as paths, each with how much, its own and below it, with a count of what is in
none. Something kept SHALL be in its category and in every collection its article is in, and SHALL say whether the person, a rule or an AI
placed it.

#### Scenario: A tree

- **WHEN** one thing is kept in "Tecnologia/Database" and one is not placed
- **THEN** the categories are "Tecnologia" with 1 and "Tecnologia/Database" with 1, and 1 is not placed

#### Scenario: Placed by its article

- **WHEN** a person puts an article they kept without a place in the collection "Home"
- **THEN** it is listed among what is kept in Home, and is not to place any more

### Requirement: Finding

The memory SHALL list newest first, a page at a time, each kept thing with its first highlight and how many highlights
and notes it has. Its row SHALL look as one of the library, with a lit bookmark that opens its note, its collections and the way out
of the memory. A search SHALL list what speaks of it best first, found by words in titles, texts, highlights and
notes and by meaning, in any language the search model knows, and SHALL list nothing when nothing stands out. Exact
words in quotes, words left out with a dash, `title:`, `author:` and `source:`, and the filters `site:`, `minutes:`, `before:` and `after:`, by the day it was kept, SHALL work as in the lists and always
hold; meaning SHALL stand in only for the other words. A collection SHALL list itself and what is below it; "-" SHALL list what is in none. What is no article of a source SHALL be listed alone when asked.

#### Scenario: Found by a note

- **WHEN** a person searches a word that is only in a note beside a highlight
- **THEN** the kept thing is listed

#### Scenario: Found by meaning

- **WHEN** a person searches "un database in un solo file" and kept an English article on SQLite
- **THEN** that article is listed first

#### Scenario: Nothing about it

- **WHEN** a person searches a subject nothing kept speaks of
- **THEN** nothing is listed

#### Scenario: By meaning, but not that

- **WHEN** a person searches "un database in un solo file -title:sqlite" and kept only an article titled "Why SQLite is enough"
- **THEN** nothing is listed

### Requirement: Memory for agents

Agents with a token SHALL be able to keep articles, search the memory, read a kept thing with its text and
highlights, list the collections, and place kept things in one through MCP; what an agent places SHALL be marked
as placed by an AI.

#### Scenario: Placed by an agent

- **WHEN** an agent places a kept thing in "Scienza/Animali"
- **THEN** it is listed under "Scienza", marked as placed by an AI

### Requirement: The memory orders itself

Every kept thing SHALL get a vector from the embedder the articles use. A kept thing that nobody placed, nor put its article in a collection by hand, SHALL be placed
beside the closest kept thing with a place, marked as placed by a rule; when none is close enough and an AI is set up,
the AI SHALL place it among the person's collections or in a short new one, marked as placed by an AI, reading the
article only as data. The reader SHALL try a kept thing once on its own; ordering on request SHALL try again what is
not placed. What a person placed SHALL never be moved, and what they took out SHALL not be placed again until they ask.

#### Scenario: Beside something similar

- **WHEN** a person keeps a funding round in "Soldi/Startup" and then keeps another funding round without a place
- **THEN** the second is placed in "Soldi/Startup", marked as placed by a rule

#### Scenario: By the AI

- **WHEN** nothing kept is close to an article about SQLite and an AI is set up, and the person orders the memory
- **THEN** it is placed where the AI says, marked as placed by an AI

### Requirement: Where the memory opens

The memory SHALL be Kept in the library. It SHALL open on the collections by name, those inside another left to it, three
highlights given back, one on a phone, others every day, and what was kept last. The whole list,
what is in no collection and the galaxy SHALL be at its end. A collection SHALL open its page. Choosing the library again SHALL open it at its first page. Something kept, or a subject to ask about,
opened from elsewhere SHALL be shown at once. The API SHALL say what came last in each collection at the top.

#### Scenario: A shelf

- **WHEN** a person chooses the collection Home
- **THEN** its page shows what is in Home and below it, and Back gives the first page again

#### Scenario: Searching

- **WHEN** a person writes "heat" in the library's field
- **THEN** the articles with it and what they kept about it take the place of the rest, and clearing the field gives it back

#### Scenario: Nothing kept

- **WHEN** a person who kept nothing opens Kept
- **THEN** it says how something is kept, and a web page can be kept from there

### Requirement: Going back in the memory

Each page of the memory SHALL have its address under `/memory`: the first page, all that is kept, something kept and a subject
asked about. Back, in the browser or on a phone, SHALL go one step at a time: from something kept to where it was opened,
from a list to Kept. Going from all to what is in no collection, or opening another kept thing beside it, SHALL not add a
step. What was searched in the library SHALL still be there after opening something found. The address a category had SHALL open the collection.

#### Scenario: Back from a list

- **WHEN** a person opens all they kept, chooses what is to place and goes back in the browser
- **THEN** they are on Kept

#### Scenario: Back from something kept

- **WHEN** a person opens something kept from a list and goes back
- **THEN** the list is there, and going back again gives Kept

#### Scenario: A reload

- **WHEN** a person reloads the page on a collection
- **THEN** the same collection is shown

### Requirement: Keeping an article

A signed-in person SHALL be able to keep an article they may see: a copy of its title, source name, address, safe
content and plain text that stays when the article or its source is gone. Keeping it again SHALL give the same kept
thing. A kept thing MAY be in collections and MAY have a note. Taking an article out of the memory SHALL leave it in the collections it was in.

Keeping SHALL never leave the article. Once it is kept, its bookmark SHALL open over the article what the memory holds
of it: its note, its collections, its highlights, sharing them and taking it out.

A kept article SHALL have one page, the article's own: opened from the memory, the galaxy or a cited source, it SHALL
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
