# collections Specification

## Purpose
The collections the AI fills: what it puts in them, the rare ones it makes, and how a person keeps or takes off what it did.

## Requirements

### Requirement: The AI puts articles in collections

When the owner has configured a model and turned collecting on, the server SHALL read each new article of the sources
followed that is in no collection, once, and put it in at most two of the person's collections, or in none when none
clearly fits. With collecting off or no model, no article SHALL be sent. A person or an agent SHALL also be able to ask
for given articles. The articles and the names SHALL reach the model as material, and a collection it names that does
not exist SHALL be ignored.

#### Scenario: A collection that fits

- **WHEN** the person has the collection "Databases" and a new article is about SQLite
- **THEN** the article is in "Databases", marked as put there by the AI

#### Scenario: Collecting off

- **WHEN** a model is configured and collecting is off
- **THEN** no article is sent to the model

### Requirement: New collections are rare and temporary

The AI SHALL make a collection only when none fits and at least two articles read together ask for it, or when asked for
one article, and at most two in a day. A collection the AI made SHALL be marked as temporary until the person keeps
it, puts an article in it or names it in a rule. A temporary collection the person emptied SHALL NOT be made again by the
AI.

#### Scenario: Two articles on a new subject

- **WHEN** two new articles fit no collection and the model proposes "Space" for both
- **THEN** both are in "Space", which is temporary

#### Scenario: One article on a new subject

- **WHEN** only one new article of those read together asks for a new collection
- **THEN** no collection is made

#### Scenario: Refused

- **WHEN** the person takes the last article out of a temporary collection
- **THEN** the collection is gone, and the AI does not make it again

### Requirement: Taking off what the AI put

A person SHALL take an article out of every collection the AI put it in with one action, on the app, the API, MCP and the
CLI. Collections the person or a rule put it in SHALL stay, and the AI SHALL NOT put it back unless asked.

#### Scenario: One button

- **WHEN** an article is in "Weekend" by the person and in "Databases" and "Space" by the AI, and the person chooses to
  remove the AI's
- **THEN** it is only in "Weekend"

### Requirement: Telling them apart

An article SHALL show which of its collections the AI put it in, and a temporary collection SHALL look different, with a
dashed outline, wherever its chip is shown; Explore and the sidebar SHALL mark it too, and its list SHALL offer to keep it.

#### Scenario: Keeping

- **WHEN** a person opens a temporary collection and chooses to keep it
- **THEN** it looks like any other collection

### Requirement: Sharing a collection as a feed

A person SHALL be able to share a collection as an Atom feed at an address that cannot be guessed, on the app, the API,
MCP and the CLI. No collection SHALL be shared until they turn it on for that one. Whoever has the address SHALL read
the feed without signing in, and nothing else. The feed SHALL hold the last 50 articles put in the collection, kept in it or in those below it, the last first, by the
person, a rule or the AI. A feed shared when what is kept was not in collections SHALL go on with only the articles put in the collection
itself, until the person shares it anew. Sharing a temporary collection SHALL make it the person's, and a shared collection SHALL stay
listed when it is empty.

#### Scenario: Off by default

- **WHEN** a person has collections and shared none
- **THEN** none has an address, and no address answers with a feed

#### Scenario: Read elsewhere

- **WHEN** a person shares "Weekend" and gives its address to another feed reader
- **THEN** the reader gets the articles of "Weekend" without signing in, and a new one once it is put there

#### Scenario: An old article

- **WHEN** a person puts an article of last year in a shared collection
- **THEN** it is the first of the feed

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks which address a collection has, or to share one
- **THEN** they are asked to sign in

#### Scenario: No such collection

- **WHEN** a person shares a name that no article and no rule uses
- **THEN** they are told that there is no such collection, and nothing is shared

#### Scenario: Shared before

- **WHEN** a person shared the collection "Home" while they had a category "Home", and Read is updated
- **THEN** the feed does not have the articles kept there

### Requirement: A shared feed ends when the person says

Turning a feed off SHALL end its address at once, and making a new address SHALL end the old one. Turning it on again
SHALL give another address. An address that ended SHALL answer as one that never was.

#### Scenario: Turned off

- **WHEN** a person turns off the feed of a collection
- **THEN** the next request to its address finds nothing

#### Scenario: A new address

- **WHEN** a person makes a new address
- **THEN** the new one answers with the feed, and the old one finds nothing

### Requirement: What a shared feed carries

A shared feed SHALL carry each article's title, source, author, date, link and at most 200 characters of its text, unless the
person chooses whole articles for that collection. It SHALL never carry newsletters from the person's mailbox, the address
of a podcast's audio, the names the person gave their sources, their notes and highlights, AI summaries, or what
they read. It SHALL ask search engines not to list it.

#### Scenario: An excerpt

- **WHEN** a person shares a collection and chooses nothing else
- **THEN** each article has a link to where it was published and only the start of its text

#### Scenario: Whole articles

- **WHEN** a person chooses whole articles
- **THEN** the feed has their whole text as Read shows it, with images from where they were published

#### Scenario: A newsletter in the collection

- **WHEN** a shared collection holds a newsletter read from the mailbox
- **THEN** the feed does not have it

### Requirement: The demo shares nothing

On the public demo no collection SHALL be shared, and no address SHALL answer with a feed.

#### Scenario: On the demo

- **WHEN** a visitor of the demo asks to share a collection
- **THEN** they are told that it is switched off there

### Requirement: A collection with an order

A collection MAY have an order of its own, in which it SHALL be listed unless another order is asked for; a new article
SHALL come last. What a person carried as a route SHALL be such a collection, with the route's name and its articles in
the same order, and what they wrote along it SHALL be in the notes of its articles. A name MAY have up to 200 characters.

#### Scenario: What was a route

- **WHEN** a server with a route of three articles and a thought after the second is updated
- **THEN** there is a collection with the route's name and the three in the same order, and the thought is in the note of the second

#### Scenario: Only thoughts

- **WHEN** a route held thoughts and no article
- **THEN** they are a page of the memory under the route's name

#### Scenario: One more

- **WHEN** a person puts another article in that collection
- **THEN** it comes last

### Requirement: One way to file

Collections SHALL be the one way a person files articles and what they keep. A collection SHALL hold the articles put in it, what is kept in
it, and what is in the collections below it, whose names begin with its own and "/". An article MAY be in many; what is no article of a
source, such as a web page or a book, SHALL be in one at most. Lists, searches, counts, changes to many articles, the API, MCP and the CLI
SHALL say the same of a collection. Taking something out of a collection SHALL take it out of those below it, and SHALL keep it if it is kept.
Nothing filed before in a category or a collection SHALL be moved or lost.

#### Scenario: What was a category

- **WHEN** a person kept an article in the category "Home/Garden" and opens the collection "Home"
- **THEN** the article is there, with every action an article has

#### Scenario: The same name

- **WHEN** a person had a collection and a category called "Databases"
- **THEN** there is one collection "Databases", with what both had

#### Scenario: Taken out and back

- **WHEN** a person takes two articles out of "Home", one of them kept in "Home/Garden", and takes that back
- **THEN** each is where it was

### Requirement: The page of a collection

A collection SHALL have one page, with the web pages and the books in it, the last few until the rest is asked for, then its articles as in any list. It SHALL lead to the collection it
is in and to those in it. The person SHALL be able to go back over the highlights of what is kept in it.

#### Scenario: Inside another

- **WHEN** a person opens "City › Transport"
- **THEN** its page leads to City, and City's leads to Transport

#### Scenario: A book

- **WHEN** a collection holds a book and no article
- **THEN** its page lists the book, and does not say that it is empty

### Requirement: Shaping the collections

A person SHALL be able to make a collection with nothing in it, call one otherwise, put it inside another or take it out, join two in one, give
one a colour, put them in an order and delete one, in the app, the API, MCP and the CLI. What was in a collection SHALL be in it under its new
name, with what is in those below it, its pin, its rules and the address it is shared at. Joining SHALL be asked for: a name that another
collection has SHALL otherwise be refused. Deleting a collection SHALL delete those below it, and SHALL leave in Read, and in any other
collection, all that was in them; what is kept SHALL stay kept, and a rule that did nothing else SHALL be paused. The AI SHALL NOT make again a collection the
person deleted. A collection made by hand, or given a colour or a place in the order, SHALL stay listed when it is empty. Renaming, moving inside, joining and
deleting SHALL be taken back whole for as long as the server remembers them, the last 20, without undoing what was filed meanwhile.

#### Scenario: Another name

- **WHEN** a person calls "Tech" "Technology", while "Tech/Databases" has articles and a rule puts new ones there
- **THEN** both collections have their new names with every article they had, and the rule puts the next ones in "Technology/Databases"

#### Scenario: The name of another

- **WHEN** a person gives a collection the name of another
- **THEN** the app says that they will become one before doing it, and the API refuses it unless it is asked to join them

#### Scenario: Deleted and taken back

- **WHEN** a person deletes a collection, puts an article in another, and takes the deletion back
- **THEN** the collection has all it had, and that article stays where it was put

#### Scenario: Inside a shared one

- **WHEN** a person puts a collection inside one that is shared, or joins it to that
- **THEN** the app says first that whoever has the address will read these too

#### Scenario: Two shared ones joined

- **WHEN** a person joins a shared collection to another
- **THEN** the address of the one that went in ends, and the other keeps its own, or has none if it was not shared

### Requirement: The page of every collection

The app SHALL have a page at `/collections` with every collection that is in no other, in the person's order, or by name until they choose one. Each SHALL show
the pictures of the last things in it, or their titles on its colour, its name and the names of those right inside it, and SHALL open its own
page. Nothing SHALL be counted. With a mouse a collection SHALL be dragged between two to put it there, or onto another to put it
inside; its menu SHALL do the same without dragging. Every list of collections in the app SHALL follow the same order. A
collection without a colour of its own SHALL have that of the one it is in, or the one that goes with its name, wherever it is named.

#### Scenario: Ordered

- **WHEN** a person drags "Work" before "Cooking"
- **THEN** "Work" comes first there, in the menu that files an article and wherever collections are listed, on every device

#### Scenario: Nothing in it

- **WHEN** a person makes a collection and puts nothing in it
- **THEN** it is there, on its colour, after a day too

### Requirement: Tidying what was never filed

The app SHALL have a page with every article and every other thing that is kept or put off and is in no collection. Those alike SHALL be in groups: with a
collection of the person when it holds things like them, or else as a new one, whose name the person can change. The person SHALL leave out of
a group what does not belong, file a group with one press or all of them, file one in another collection, and take it back. What resembles nothing SHALL be
listed apart, to be chosen and filed by hand. Nothing SHALL be filed without the person, and no AI SHALL be asked. The API, MCP and the CLI SHALL give the
same groups.

#### Scenario: One press

- **WHEN** a person put off three articles on space and has a collection with others on it
- **THEN** the three are under that collection, and one press puts them there

#### Scenario: A new one

- **WHEN** several things are alike and no collection holds their like
- **THEN** they are a group with a name for a new collection, or a place to write it

#### Scenario: Taken back

- **WHEN** a person files every group and then undoes it
- **THEN** all of it is unfiled again and back on the page

#### Scenario: Nothing to do

- **WHEN** all that is kept or put off is in a collection
- **THEN** the page says so

### Requirement: The likely collections first

Wherever a person chooses a collection for something, those that hold things like it SHALL come first, marked, and what is written in the field SHALL leave
only those with it in their name, whatever the capitals and the accents. A suggestion that comes late SHALL NOT move the list. The arrows
SHALL go through the list from the field.

#### Scenario: Filing from the keyboard

- **WHEN** a person on an article presses `c`, writes "spa" and presses the down arrow and Enter
- **THEN** the article is in "Science/Space"

### Requirement: Many kept things at once

A person SHALL be able to choose many kept things in a list, or all of it, put them in a collection or take them out of one, and take them out of the
memory after a question. One undo SHALL give each back its collections, its note, its highlights and its text.

#### Scenario: Taken out and back

- **WHEN** a person takes ten things out of the memory and undoes it
- **THEN** the ten are kept as before, with their notes, highlights and collections
