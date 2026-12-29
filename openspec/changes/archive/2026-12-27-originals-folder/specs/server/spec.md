## MODIFIED Requirements

### Requirement: Backups

The server SHALL write a backup of its database and secrets to its data folder once a day and keep the newest 7, or as
many as `OTR_BACKUPS` says (0 keeps none); the public demo SHALL keep none. Each backup SHALL be one archive whose
manifest gives the app's and the database's versions, the size and SHA-256 of each file, and the originals of books and
documents it needs. Those originals SHALL be in a folder beside the archives, each once however many backups need it, and
SHALL go from there only when no backup left needs them. A person SHALL list
backups and make one now on the API, MCP and the CLI, and download one in the app; a token's download and the
demo SHALL be refused. Restoring SHALL need the server stopped, check every file against the manifest, refuse a backup
from a newer version, keep what it replaces, and name each original it cannot find.

#### Scenario: The daily backup

- **WHEN** a day has passed since the newest backup
- **THEN** the server writes a new one, and the oldest beyond the number kept goes

#### Scenario: The same books every day

- **WHEN** seven backups are made and no book was added
- **THEN** each original is beside them once

#### Scenario: Signed out

- **WHEN** someone signed out asks for the list of backups
- **THEN** the answer is 401

#### Scenario: A token downloads a backup

- **WHEN** a token asks to download a backup
- **THEN** the answer is 403, and the list and making one now still work with it

#### Scenario: A damaged backup

- **WHEN** the owner restores a backup whose database does not match its checksum
- **THEN** the restore stops before touching anything and says the backup is damaged

#### Scenario: Restored elsewhere

- **WHEN** the owner restores a backup into an empty data folder, with the folder of originals beside the archive
- **THEN** the articles are there and their originals open

#### Scenario: Restored without the originals

- **WHEN** the owner restores a backup and some of its originals are missing or damaged
- **THEN** everything else is restored, and the command names each of them and says where to put it

#### Scenario: A backup from before the originals had a folder

- **WHEN** the owner restores a backup that has the originals in its database
- **THEN** they open, and move to the folder after the start
