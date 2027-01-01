## ADDED Requirements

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

## MODIFIED Requirements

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
