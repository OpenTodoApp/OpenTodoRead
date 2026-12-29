## ADDED Requirements

### Requirement: Deciding on many articles at once

In a list of articles, and in the parts of the library that hold articles, a person SHALL be able to choose several: from a button
over the list, from the sheet of an article, with a key, or with a click held with the key that adds to a choice. While they choose, a
press on a row SHALL choose it or leave it instead of opening it, a press with Shift SHALL choose the rows between, and a bar SHALL
say how many are chosen. The bar SHALL choose at once everything the list holds, or everything one source of those chosen has in the
list, also what is not on the screen, up to 5000 articles, and SHALL say the number before anything is done.

The bar SHALL have the decisions every article has, in the same order: read, later, keep, skip, and a collection. Each SHALL do to
every chosen article what it does to one, except that skipping leaves alone what was read, and does not put what was never opened
among the recent ones. When all those chosen are read, read SHALL take it back. More than 50 SHALL be kept only after a yes, and not
more than 500 at once. After a decision the choice SHALL be over, and one Undo SHALL give every article back its state, its place, its
collections and its place among what is lined up, and take out of the memory what the decision put there, unless the person wrote or
highlighted in it meanwhile. Going to another list SHALL end the choice. When the server cannot be reached nothing SHALL change, and the
choice SHALL stay.

#### Scenario: Some by hand

- **WHEN** a person chooses three rows of a list and presses later
- **THEN** the three leave the unread and are under To read, and Undo brings them back

#### Scenario: Everything of a source

- **WHEN** a person looking at all their articles chooses one of a source, then everything of that source
- **THEN** the bar says how many there are in that list, also beyond those in view, and skip leaves none of them unread there

#### Scenario: One left out

- **WHEN** a person chooses everything in a list, presses one row to leave it, and marks the others read
- **THEN** that one is still unread

#### Scenario: A list shown five at a time

- **WHEN** a person looking at five of 42 unread articles chooses everything in the list
- **THEN** the bar says 42

#### Scenario: Undo gives back what was there

- **WHEN** a person skips articles, one of which was left halfway, and undoes it
- **THEN** that one is started again, and opens where they stopped

#### Scenario: Out of the way

- **WHEN** a person who is choosing presses Escape or the button that ends it, or goes to another list
- **THEN** nothing is chosen, nothing changed, and a press on a row opens it again

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for the ids of a list, changes articles or undoes a change
- **THEN** the answer is 401

#### Scenario: Not a change

- **WHEN** a script sends no ids, more than 5000, a decision that is not one, or an undo that is over
- **THEN** the answer is 400, or 404 for the undo, and nothing changes
