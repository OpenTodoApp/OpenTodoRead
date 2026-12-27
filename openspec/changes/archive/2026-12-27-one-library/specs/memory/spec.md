## MODIFIED Requirements

### Requirement: Keeping an article

A signed-in person SHALL be able to keep an article they may see: a copy of its title, source name, address, safe
content and plain text that stays when the article or its source is gone. Keeping it again SHALL give the same kept
thing. A kept thing MAY be in a category and MAY have a note.

Keeping SHALL never leave the article. Once it is kept, its bookmark SHALL open over the article what the memory holds
of it: its note, its category, its highlights, sharing them and taking it out.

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

### Requirement: Where the memory opens

The memory SHALL be Kept in the library. It SHALL open on its categories at the top and the collections by name, three
highlights given back, one on a phone, others every day, and what was kept last. The whole list,
what has no category and the galaxy SHALL be at its end. A category SHALL open the list, named after it, from which one action leads back, and choosing the library again SHALL open it at its first page. Something kept, or a subject to ask about,
opened from elsewhere SHALL be shown at once. The API SHALL say what came last in each category at the top.

#### Scenario: A shelf

- **WHEN** a person chooses the category Home
- **THEN** the list shows what is kept under Home and below it, and Back gives the first page again

#### Scenario: Searching

- **WHEN** a person writes "heat" in the library's field
- **THEN** the articles with it and what they kept about it take the place of the rest, and clearing the field gives it back

#### Scenario: Nothing kept

- **WHEN** a person who kept nothing opens Kept
- **THEN** it says how something is kept, and a web page can be kept from there

### Requirement: Going back in the memory

Each page of the memory SHALL have its address under `/memory`: the first page, a category, something kept and a subject
asked about. Back, in the browser or on a phone, SHALL go one step at a time: from something kept to where it was opened,
from a list to Kept. Changing category in the list, or opening another kept thing beside it, SHALL not add a
step. What was searched in the library SHALL still be there after opening something found.

#### Scenario: Back from a list

- **WHEN** a person opens a shelf, chooses another category and goes back in the browser
- **THEN** they are on Kept

#### Scenario: Back from something kept

- **WHEN** a person opens something kept from a list and goes back
- **THEN** the list is there, and going back again gives Kept

#### Scenario: A reload

- **WHEN** a person reloads the page on a category
- **THEN** the same category is shown

## REMOVED Requirements

### Requirement: Routes

**Reason**: The maintainer no longer wants routes (2026-12-27): they are a second way to order what is kept.

**Migration**: Each route is a collection with an order; see "A collection with an order" in collections.

### Requirement: What could continue a route

**Reason**: The maintainer no longer wants routes (2026-12-27): they are a second way to order what is kept.

**Migration**: Each route is a collection with an order; see "A collection with an order" in collections.

### Requirement: Routes in the app

**Reason**: The maintainer no longer wants routes (2026-12-27): they are a second way to order what is kept.

**Migration**: Each route is a collection with an order; see "A collection with an order" in collections.

### Requirement: Routes for agents and in the export

**Reason**: The maintainer no longer wants routes (2026-12-27): they are a second way to order what is kept.

**Migration**: Each route is a collection with an order; see "A collection with an order" in collections.

### Requirement: The first route

**Reason**: The maintainer no longer wants routes (2026-12-27): they are a second way to order what is kept.

**Migration**: Each route is a collection with an order; see "A collection with an order" in collections.
