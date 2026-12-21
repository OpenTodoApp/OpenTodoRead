## ADDED Requirements

### Requirement: Reading offline

The app SHALL register a service worker that keeps the app's files and the last answer of each reading request, so it
opens and shows the five, the lists and the articles already opened without a network, with a line that says it is the
copy on the device. Writes SHALL need the network. The copy SHALL be deleted when the person signs out or the server
answers that the session is over.

#### Scenario: On a train

- **WHEN** a person opened their five this morning and opens Read again without a network
- **THEN** the five are shown, each opens whole, and a line says this is the copy on the device

#### Scenario: Signing out

- **WHEN** a person signs out
- **THEN** the reading data kept for offline is deleted from the device

### Requirement: Sharing to Read

The installed app SHALL be a share target. A page shared to it SHALL open a sheet with the page and three choices, each
with a line that says what happens: follow its site (the preview of Add a source with the address), what the person
already knows about it (the memory's dossier on its title), and a search of what they follow.

#### Scenario: Following a site from the browser

- **WHEN** a person shares a page of ilpost.it to Read and chooses Follow ilpost.it
- **THEN** Add a source opens with the address and shows the preview before anything is followed
