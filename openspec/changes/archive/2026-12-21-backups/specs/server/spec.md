## ADDED Requirements

### Requirement: Backups

The server SHALL write a backup of its database and secrets to its data folder once a day and keep the newest 7, or as
many as `OTR_BACKUPS` says (0 keeps none); the public demo SHALL keep none. Each backup SHALL be one archive whose
manifest gives the app's and the database's versions and the size and SHA-256 of each file. The owner SHALL list
backups and make one now on the API, MCP and the CLI, and download one in the app; a member, a token's download and the
demo SHALL be refused. Restoring SHALL need the server stopped, check every file against the manifest, refuse a backup
from a newer version, and keep what it replaces.

#### Scenario: The daily backup

- **WHEN** a day has passed since the newest backup
- **THEN** the server writes a new one, and the oldest beyond the number kept goes

#### Scenario: Signed out

- **WHEN** someone signed out asks for the list of backups
- **THEN** the answer is 401

#### Scenario: A token downloads a backup

- **WHEN** the owner's token asks to download a backup
- **THEN** the answer is 403, and the list and making one now still work with it

#### Scenario: A damaged backup

- **WHEN** the owner restores a backup whose database does not match its checksum
- **THEN** the restore stops before touching anything and says the backup is damaged
