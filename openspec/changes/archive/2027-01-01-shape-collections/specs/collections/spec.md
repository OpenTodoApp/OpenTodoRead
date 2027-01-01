## ADDED Requirements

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
