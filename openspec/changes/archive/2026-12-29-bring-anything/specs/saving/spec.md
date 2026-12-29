## ADDED Requirements

### Requirement: Bringing what is at hand

In the app, files let go anywhere on it SHALL be put in Later, and a text pasted outside a field SHALL open the dialog that saves it, whose
field takes an address or a text. The first line of a text SHALL be its title when it is short. A picture pasted SHALL be saved too. The
dialog SHALL offer to put what is saved in a collection.

#### Scenario: A pasted text

- **WHEN** a person copies a few paragraphs from anywhere, pastes them on a list and saves
- **THEN** they are an article in Later, titled by their first line

## MODIFIED Requirements

### Requirement: A file to read

A person SHALL be able to put an EPUB, PDF, Word (.docx), Markdown, text or HTML file, or a picture (PNG, JPEG, GIF, WebP), of up to 50 MB in Later, in the app, on the API and with `otr`;
an agent SHALL be able to do so with a text. It SHALL be an article of the source of saved pages, with the title and the author the
file names, or else the file's name. The same file again SHALL be the same article. What is in a file SHALL be cleaned as any fetched
page, and nothing it names SHALL be asked of another server but images of the web, through the image route. A link to a
place in the same file SHALL go to that place, and one to a place it does not have SHALL be only words. The demo SHALL take no file.

#### Scenario: A book

- **WHEN** a person brings an EPUB
- **THEN** its chapters are one article, in the book's order, with its cover and its pictures

#### Scenario: A PDF

- **WHEN** a person brings a PDF with text in it
- **THEN** its text is in paragraphs under its titles, without the page numbers and what repeats on every page

#### Scenario: Pictures of pages

- **WHEN** a PDF has no text
- **THEN** it is saved with its title, it opens on its pages, and its original opens

#### Scenario: Locked

- **WHEN** a file has a password or the lock of its shop
- **THEN** the answer says so and nothing is saved

#### Scenario: The contents of a book

- **WHEN** a person presses a chapter in the contents of a book
- **THEN** the text goes to the start of that chapter, and the article stays open at the same address

#### Scenario: A note

- **WHEN** a person presses the number of a note, then the note's link back
- **THEN** the text goes to the note, then back to the number with its sentence in sight, also when the book keeps its notes on pages out of its order

#### Scenario: A Word document

- **WHEN** a person brings a .docx with headings, lists, a table, a footnote and a picture
- **THEN** the article has them, without what was deleted with changes tracked, and the number of the note goes to the note

