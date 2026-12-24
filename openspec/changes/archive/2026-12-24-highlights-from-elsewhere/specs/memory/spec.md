## ADDED Requirements

### Requirement: Bringing in highlights

A signed-in person SHALL be able to bring into the memory what they highlighted on a Kindle, from the file it keeps, or in
Readwise, from the CSV it gives, and SHALL first see how many books it holds and how many highlights are new. What has no
address, such as a book, SHALL be one kept thing with its title and author, in a category named after where it comes from,
whose text is its highlights, each with its note and the day it was made. It SHALL be searched, asked about, put in routes and
given back as any other. A highlight made longer on a Kindle SHALL be there once, as it was last. An address in the file SHALL
be brought in as a saved link, with its highlights.

Bringing in the same file again SHALL add only what is new, and SHALL NOT bring back a highlight the person took away. It
SHALL be possible in the app, on the API and the CLI; an agent SHALL be able to bring in highlights it gives. The demo SHALL
bring in nothing.

#### Scenario: Seen first

- **WHEN** a person chooses the `My Clippings.txt` of their Kindle
- **THEN** they see how many books it has and how many highlights are new, and nothing is kept until they say so

#### Scenario: After another book

- **WHEN** the file is brought in again with highlights made since
- **THEN** only those are added, each to its book

#### Scenario: Another file

- **WHEN** the file is of no app Read knows
- **THEN** the server answers 400 and nothing is kept

#### Scenario: Signed out

- **WHEN** someone signed out sends a file
- **THEN** the server answers 401
