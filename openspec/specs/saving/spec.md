# saving Specification

## Purpose
How a page from outside the sources a person follows comes in to be read later, by its address or as a browser shows it.

## Requirements

### Requirement: A page for later

A person SHALL be able to put any web page in Later by its address, in the app, from a phone's share sheet, on the API, over MCP and
with `otr`, whether or not they follow its site. It SHALL be an article like any other, dated when it was saved, of a source made with the
first one, and SHALL NOT be in the memory until kept. The page of an article they have already SHALL be that article. A page whose text
cannot be read SHALL be saved with its title and address. The demo SHALL ask no site for a page.

#### Scenario: From elsewhere

- **WHEN** a person saves `https://example.org/post?utm_source=mail` and does not follow example.org
- **THEN** its text is an article under Later at `https://example.org/post`, and the memory is as it was

#### Scenario: Read before

- **WHEN** a person saves the page of an article they have read
- **THEN** that article is under Later again, and there is still one

#### Scenario: Not an address

- **WHEN** what is given is not the address of a web page
- **THEN** the answer is 400 and nothing is saved

### Requirement: A page as it is seen

A request that brings the page's HTML SHALL be saved from it, and its site SHALL NOT be asked. The HTML SHALL be cleaned as any fetched
page's. When the article is there already, the longer text SHALL stay.

#### Scenario: Behind a sign-in

- **WHEN** the extension sends a page that only who signed in can read
- **THEN** the article has its whole text, without scripts, and no request goes to that site

### Requirement: The source of saved pages

The source of saved pages SHALL be renamed, put in a folder and unfollowed like any other. It SHALL never be fetched, SHALL need no care,
SHALL lose no page because others came, and SHALL be neither in the OPML list nor in the feed of a shared collection.

#### Scenario: A shared collection

- **WHEN** a saved page is in a collection whose feed is shared
- **THEN** the feed does not have it

### Requirement: The browser extension

The extension SHALL save the page in front of the person when they press its button, then offer to keep it and to highlight the words
selected. It SHALL see no other page, and SHALL talk only to the server the person named, with a token kept in that browser alone.

#### Scenario: Selected words

- **WHEN** a person selects a sentence, presses the button and chooses to highlight
- **THEN** the page is kept in the memory with that sentence highlighted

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
