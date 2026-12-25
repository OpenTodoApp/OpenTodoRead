## MODIFIED Requirements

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
- **THEN** it is saved with its title, it opens on its pages, and its original opens

#### Scenario: Locked

- **WHEN** a file has a password or the lock of its shop
- **THEN** the answer says so and nothing is saved

## ADDED Requirements

### Requirement: The pages of a PDF

A PDF with text SHALL open as text, and a person SHALL be able to see its original pages in its place, in the app, and go back to
where they were in the text. The pages SHALL have their number, a way to go to one, and a zoom that stays at the same
height of the same page. A PDF without text SHALL open on its pages. What draws them SHALL be asked for only when the pages are shown, SHALL come
from Read's own server, and SHALL NOT run what a PDF carries.

#### Scenario: A figure

- **WHEN** a person reading a PDF as text chooses its pages
- **THEN** they see its pages, figures and formulas included, and choosing the text again puts them back where they were

#### Scenario: Text only

- **WHEN** a person reads a PDF as text and never chooses its pages
- **THEN** nothing that draws pages is loaded

#### Scenario: Another file

- **WHEN** an article is not a PDF
- **THEN** there is nothing to choose

#### Scenario: To the end

- **WHEN** a person who put a PDF off reaches the end of its last page
- **THEN** it is read, as when they reach the end of its text

#### Scenario: It cannot be drawn

- **WHEN** the file cannot be opened or the server does not answer
- **THEN** the app says that the pages cannot be shown
