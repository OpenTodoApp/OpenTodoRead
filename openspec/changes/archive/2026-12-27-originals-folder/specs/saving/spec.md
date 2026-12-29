## MODIFIED Requirements

### Requirement: The original is kept

The file SHALL be kept as it came, once, in the data folder and not in the database, and SHALL be given back to the person signed in.
Every backup SHALL be able to give it back. The name a file came with SHALL never decide where it is written. Originals that an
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
