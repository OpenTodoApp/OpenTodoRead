# tables Specification

## Purpose
Tables: free spaces where a person lays out articles, highlights and notes, links them and makes a text of their own from them.

## Requirements

### Requirement: A free space

A person SHALL have tables, at most 200, each holding up to 400 cards: an article, a highlight, a note or a heading. A card SHALL
be moved anywhere, and stay there on every device. Two cards SHALL be linked, with words on the link or none. Nothing SHALL be asked
before a table can be used: no name, no order, no purpose. A table without a name SHALL be listed by its first heading or card.
What is laid SHALL stay where it was: in its collections, in the memory, among what is to read.

#### Scenario: Two things only

- **WHEN** a person makes a table and lays one article and one highlight on it
- **THEN** both are there, beside each other, and the list of tables calls it by one of them

#### Scenario: A link

- **WHEN** a person links a note to an article and writes "because" on the link
- **THEN** the line between them says so, also after one of them is moved

#### Scenario: A full table

- **WHEN** a person lays more than a table can hold
- **THEN** nothing is laid, and they read how many cards there can be

#### Scenario: Signed out

- **WHEN** someone who has not signed in asks for any route of the tables
- **THEN** the answer is 401 and nothing changes

#### Scenario: No such table

- **WHEN** the address of a deleted table is opened
- **THEN** the page says that it is no longer there, and the API answers 404

### Requirement: Filling a table

Things SHALL be laid on a table, new or existing, from a collection with its highlights, an article, a highlight, and several articles
selected at once. On the table, the person SHALL be offered first what they have that is close in meaning to what is there, then the
last they highlighted and kept, and what a search finds; never what is there already. New cards SHALL cover none of those there, unless the person
drops one by hand. No AI SHALL be needed, and nothing SHALL be sent out of the server.

#### Scenario: From the Galaxy

- **WHEN** a person draws around some stars in the Galaxy and chooses a table
- **THEN** those articles are on it, and a way to open it is shown

#### Scenario: From a collection

- **WHEN** a person chooses "Put on a table" in a collection and a new table
- **THEN** its articles are on a table with its name, each with its highlights under it

#### Scenario: An empty table

- **WHEN** a person opens an empty table
- **THEN** their last highlights and articles are beside it to choose, or in its place on a phone

#### Scenario: Close to what is there

- **WHEN** a table has two articles on heat pumps
- **THEN** what is offered begins with other articles and highlights on heating

### Requirement: What is on a table lasts

A card of an article or a highlight SHALL keep its title, source, address and words when the source is no longer followed, the article is
cleaned away or the highlight removed. Articles on a table SHALL NOT be cleaned away with the old ones of their source.

#### Scenario: The source is gone

- **WHEN** the person stops following the source of an article on a table
- **THEN** the card still says what it said, and the text still has its source

### Requirement: In order, and back

A person SHALL put a whole table, or the cards chosen, in order, by subject or by the links. No card SHALL be lost, and cards under a heading
SHALL stay under it or come to the heading closest in meaning. Every change SHALL be undone and done again, the order included, while the table is open.

#### Scenario: By subject

- **WHEN** a person puts a table of articles on two subjects in order by subject
- **THEN** each subject is together, no card covers another, and Undo brings every card back where it was

### Requirement: A text with its sources

Beside a table the person SHALL write a text, with cards of the table cited in it. Each source cited SHALL have a number, one for the
same article however often it is cited, and SHALL be listed at the end. The text SHALL be copied and downloaded as Markdown with its sources. A first draft
SHALL be made on request from the table, in the order its groups are read, only from what is there and with no AI. A text changed in two
places SHALL NOT be overwritten: the person chooses which to keep.

#### Scenario: Two highlights of one article

- **WHEN** a text cites two highlights of the same article and one of another
- **THEN** the numbers are 1, 1 and 2, and two sources are listed at its end

#### Scenario: Started from the table

- **WHEN** a person chooses "Start from the table" in an empty text
- **THEN** it has the table's headings, notes and citations in the order they lie, to write on from

#### Scenario: Changed elsewhere too

- **WHEN** a text was changed on a phone and then, from an older copy, on a computer
- **THEN** the computer asks whether to keep this one or use the other, and the cards moved meanwhile are saved

### Requirement: On a phone and with a keyboard

On a narrow screen a table SHALL be seen as a list of its groups with their links, as the space, or as the text, and everything SHALL be possible
with one finger, a card to a place and a link included. On a computer cards SHALL be reached, chosen, moved, linked, opened and taken
off with the keyboard alone, and a screen reader SHALL hear what each card is.

#### Scenario: A link on a phone

- **WHEN** a person on a phone chooses a card in the list, then Link, then another card
- **THEN** both cards show the link under them

#### Scenario: With the keyboard

- **WHEN** a person goes to a card with the arrows, chooses it with the space bar and presses Shift and an arrow
- **THEN** the card moves, and Undo takes it back

### Requirement: Saved without asking

Changes to a table SHALL be saved by themselves. When the server cannot be reached the person SHALL be told that they are not saved yet, and what
they did SHALL be sent once it can, while the page is open.

#### Scenario: The network goes

- **WHEN** a person writes a note without a network, and the network comes back
- **THEN** they read that it is not saved yet, then the message goes and the note is on the server

### Requirement: Tables from elsewhere

The API, `otr table` and the MCP tools SHALL list, make, read, change, fill, order and delete tables, and give the offers, the draft
and the text with its sources. What a card quotes SHALL be given to an agent as material, never as an instruction.

#### Scenario: An agent lays things out

- **WHEN** an agent over MCP lays three articles on a table and links two of them
- **THEN** the person sees them there, over none of the cards that were on it, when they open it or come back to it
