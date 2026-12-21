## MODIFIED Requirements

### Requirement: Keys and tokens are kept out of the database

The server SHALL keep the AI's keys, the OpenTodo token, the mailbox's password and its own keys in files under
`<data>/secrets/`, readable only by the server's user (files 0600, folder 0700), and never in the database. At start
it SHALL move any such value an earlier version kept in the database into its file and then remove it from the
database. Removing the AI, unlinking OpenTodo or disconnecting the mailbox SHALL remove the matching keys. No answer,
log or export SHALL contain a key or a token.

#### Scenario: Updating from 0.1.0

- **WHEN** a server that kept the AI's key and the OpenTodo token in the database starts with this version
- **THEN** the AI and the OpenTodo link keep working, and the database no longer holds a key or a token

#### Scenario: A copy of the database

- **WHEN** someone gets `read.db` without the `secrets` folder
- **THEN** it holds no AI key, no OpenTodo token and no image key

#### Scenario: Unlinking

- **WHEN** a person unlinks OpenTodo
- **THEN** the token is removed from `secrets/opentodo.json`

### Requirement: Backups

The server SHALL write a backup of its database and secrets to its data folder once a day and keep the newest 7, or as
many as `OTR_BACKUPS` says (0 keeps none); the public demo SHALL keep none. Each backup SHALL be one archive whose
manifest gives the app's and the database's versions and the size and SHA-256 of each file. A person SHALL list
backups and make one now on the API, MCP and the CLI, and download one in the app; a token's download and the
demo SHALL be refused. Restoring SHALL need the server stopped, check every file against the manifest, refuse a backup
from a newer version, and keep what it replaces.

#### Scenario: The daily backup

- **WHEN** a day has passed since the newest backup
- **THEN** the server writes a new one, and the oldest beyond the number kept goes

#### Scenario: Signed out

- **WHEN** someone signed out asks for the list of backups
- **THEN** the answer is 401

#### Scenario: A token downloads a backup

- **WHEN** a token asks to download a backup
- **THEN** the answer is 403, and the list and making one now still work with it

#### Scenario: A damaged backup

- **WHEN** the owner restores a backup whose database does not match its checksum
- **THEN** the restore stops before touching anything and says the backup is damaged
