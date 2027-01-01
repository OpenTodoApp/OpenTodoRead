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
selected. It SHALL see no other page but those the person opens on the sites they chose for whole articles, and SHALL talk only to the
server the person named, with a token kept in that browser alone.

#### Scenario: Selected words

- **WHEN** a person selects a sentence, presses the button and chooses to highlight
- **THEN** the page is kept in the memory with that sentence highlighted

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

### Requirement: The original is kept

The file SHALL be kept as it came, once, in the data folder (or in the owner's storage) and not in the database, and SHALL be given back to the person signed in.
Every backup SHALL be able to give it back, but one that is in the owner's storage. The name a file came with SHALL never decide where it is written. Originals that an
earlier version kept in the database SHALL move by themselves while the server works, and SHALL open before, during and after the
move. One SHALL leave the database only when its copy has been read back and is the same.

#### Scenario: Given back

- **WHEN** a person opens the original of a book
- **THEN** they get the same bytes, under the file's name

#### Scenario: Signed out

- **WHEN** someone signed out asks for an original
- **THEN** the answer is 401

#### Scenario: The move stops halfway

- **WHEN** the server stops while the originals are moving, and starts again
- **THEN** every original opens, and the move goes on with those that are left

#### Scenario: The disk is nearly full

- **WHEN** there is no room to move an original
- **THEN** it stays where it was and opens as before, the log says why, and the move is tried again another day

#### Scenario: An original is missing

- **WHEN** a person opens an original whose file is no longer in the data folder
- **THEN** the answer says that the original is missing, and the article's text and highlights are still there

#### Scenario: Brought in again

- **WHEN** a person brings in the same file as an original that is missing
- **THEN** it opens again, in the article it had, and there is no second article

#### Scenario: Nothing needs it any more

- **WHEN** the article of an original has been gone for more than a day
- **THEN** its file goes from the folder of originals, and stays beside the backups while one of them needs it

### Requirement: A file made to break its reader

A PDF SHALL be read by a process apart, with none of the server's settings, for at most two minutes and one gigabyte. Where that process
cannot be started, a PDF SHALL be refused and SHALL NOT be read by the server itself.

#### Scenario: It never ends

- **WHEN** reading a PDF takes longer
- **THEN** that process ends, the answer says that the file cannot be read, and the server goes on

#### Scenario: No process apart

- **WHEN** the system does not let the server start its own program again
- **THEN** the answer says that this server cannot read PDFs, and other files are read as before

### Requirement: A video with its words

The page of a YouTube video SHALL be one article however its address is written, that of a followed channel included. What is said in it
SHALL be taken only from who saves it, or from the file of their library in another app: Read SHALL NOT ask YouTube for it. With it, the article SHALL have what is said with its times, under
the text it came with, to read, search, highlight and translate like any other. Without it, a video by its address SHALL have its title,
channel and picture.

#### Scenario: From the browser

- **WHEN** a person saves the page of a video with the extension
- **THEN** the article under Later has its description and its transcript, and the transcript's panel in the page is as it was

#### Scenario: Of a followed channel

- **WHEN** the video saved is already an article of a channel
- **THEN** that article gets the transcript, and there is still one

#### Scenario: No transcript

- **WHEN** YouTube shows none for the video
- **THEN** the video is saved, and the extension says it has none

### Requirement: The player of a video

An article that is the page of a video, or a page of one kept in the memory, SHALL show its still picture, through this server. Its player SHALL be loaded from YouTube only when
the person presses it, or a paragraph with a time, and SHALL then play from there and stay in view until closed.
While it plays the paragraph being said SHALL stand out and SHALL stay in view under the player, unless the person moved elsewhere in the
article. The app SHALL run no script of YouTube's for this, and SHALL take from the player only its time and whether it plays; when the
player does not say them, the rest SHALL work the same.

#### Scenario: Only reading

- **WHEN** a person reads the transcript of a video and presses nothing
- **THEN** their browser sends nothing to YouTube

#### Scenario: From a paragraph

- **WHEN** they press a paragraph said at 1:15
- **THEN** the video plays from there

#### Scenario: In the memory

- **WHEN** they open a video of the memory that is no article
- **THEN** its player is above its text, or above its link when it has no text, and plays the same way

#### Scenario: Reading along

- **WHEN** the video goes from what is said at 1:15 to what is said at 1:30
- **THEN** the paragraph of 1:30 stands out, and comes into view if they were at the one before

#### Scenario: Reading something else

- **WHEN** they scrolled away from what is being said
- **THEN** the page stays where they are

#### Scenario: The same paragraph again

- **WHEN** they press the paragraph they had pressed before
- **THEN** the video goes back to it

### Requirement: Whole as the person opens it

A person SHALL be able to choose, site by site and off at first, that the extension gives Read the articles they open there as they see
them, and to stop. The article Read has at that address SHALL get the text when it is longer than its own. Nothing else SHALL be saved, put
in Later or marked read, and an article whose source or person wants the feed's text SHALL stay as it is. The extension SHALL open no
page by itself, and SHALL send no cookie or password. The app SHALL show the whole text when the person comes back to the article.

#### Scenario: A newsletter the person pays for

- **WHEN** a person signed in to a site they chose opens an article whose feed gives only the first lines
- **THEN** the article has its whole text in Read, and is where it was

#### Scenario: Not an article of theirs

- **WHEN** they open a page of that site that Read does not have
- **THEN** nothing is saved

#### Scenario: Signed out

- **WHEN** the page shows less than Read has
- **THEN** the article keeps the longer text

### Requirement: Bringing what is at hand

In the app, files let go anywhere on it SHALL be put in Later, and a text pasted outside a field SHALL open the dialog that saves it, whose
field takes an address or a text. The first line of a text SHALL be its title when it is short. A picture pasted SHALL be saved too. The
dialog SHALL offer to put what is saved in a collection.

#### Scenario: A pasted text

- **WHEN** a person copies a few paragraphs from anywhere, pastes them on a list and saves
- **THEN** they are an article in Later, titled by their first line

### Requirement: The window says that it takes files
The window that saves something SHALL have, in sight, a place to drop files with a button to choose one or several, and SHALL say which kinds Read reads and how
large they can be. Under a finger it SHALL have the button alone.

#### Scenario: Files let go on it
- **WHEN** a person drops three files on the window
- **THEN** all three are saved, in the collection written there

### Requirement: Originals in the owner's storage
The operator SHALL be able to have the originals kept in S3-compatible storage of theirs, by variables that are off at first and that no person, token or request can
change. Every original SHALL be sent there, and one SHALL leave the data folder only when the storage lists it with its size. Opened, it SHALL come back
to the data folder, and SHALL be given only if it is the same file. What was opened last SHALL stay in the data folder, up to a limit. Each server SHALL have a folder
of its own in the storage, and SHALL remove from it only originals that no article has had for 30 days. Nothing but the originals SHALL be sent.

#### Scenario: A book read last year
- **WHEN** a person opens the original of a book that is only in the storage
- **THEN** they get the same bytes as they brought in

#### Scenario: The storage does not answer
- **WHEN** a person opens an article made from a file while the storage is down
- **THEN** its text and highlights are there, and asking for the original says that the storage does not give it now

#### Scenario: Changed in the storage
- **WHEN** a file of the storage is no longer the one its name says
- **THEN** it is given to nobody

#### Scenario: A backup
- **WHEN** a backup is made of a server whose originals are in the storage
- **THEN** it names them without holding them, and a server restored from it opens them with the same variables

#### Scenario: Half of the variables
- **WHEN** the server starts with an address and no key
- **THEN** it does not start, and says which variables are needed together
