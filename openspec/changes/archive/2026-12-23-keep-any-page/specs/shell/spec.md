## MODIFIED Requirements

### Requirement: Sharing to Read

The installed app SHALL be a share target. A page shared to it SHALL open a sheet with the page and four choices, each
with a line that says what happens: keep the page in the memory, where it opens once it is read; follow its site (the preview of Add a source with the address), what the person
already knows about it (the memory's dossier on its title), and a search of what they follow.

#### Scenario: Following a site from the browser

- **WHEN** a person shares a page of ilpost.it to Read and chooses Follow ilpost.it
- **THEN** Add a source opens with the address and shows the preview before anything is followed

#### Scenario: Keeping a page from the browser

- **WHEN** a person shares a page to Read and chooses to keep it
- **THEN** the sheet says the page is being read, and then the page opens in the memory
