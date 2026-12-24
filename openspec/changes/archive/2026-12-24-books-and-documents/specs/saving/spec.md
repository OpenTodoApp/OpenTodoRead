## ADDED Requirements

### Requirement: A file to read

A person SHALL be able to put an EPUB, PDF, Markdown, text or HTML file of up to 50 MB in Later, in the app, on the API and with `otr`;
an agent SHALL be able to do so with a text. It SHALL be an article of the source of saved pages, with the title and the author the
file names, or else the file's name. The same file again SHALL be the same article. What is in a file SHALL be cleaned as any fetched
page, and nothing it names SHALL be asked of another server but images of the web, through the image route. The demo SHALL take no file.

#### Scenario: A book

- **WHEN** a person brings an EPUB
- **THEN** its chapters are one article, in the book's order, with its cover and its pictures

#### Scenario: A PDF

- **WHEN** a person brings a PDF with text in it
- **THEN** its text is in paragraphs under its titles, without the page numbers and what repeats on every page

#### Scenario: Pictures of pages

- **WHEN** a PDF has no text
- **THEN** it is saved with its title, says that it has none, and its original opens

#### Scenario: Locked

- **WHEN** a file has a password or the lock of its shop
- **THEN** the answer says so and nothing is saved

### Requirement: The original is kept

The file SHALL be kept as it came, in the database and so in every backup, and SHALL be given back to the person signed in.

#### Scenario: Given back

- **WHEN** a person opens the original of a book
- **THEN** they get the same bytes, under the file's name

### Requirement: A file made to break its reader

A PDF SHALL be read by a process apart, with none of the server's settings, for at most two minutes and one gigabyte.

#### Scenario: It never ends

- **WHEN** reading a PDF takes longer
- **THEN** that process ends, the answer says that the file cannot be read, and the server goes on
