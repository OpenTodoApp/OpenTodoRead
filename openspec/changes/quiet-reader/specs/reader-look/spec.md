## ADDED Requirements

### Requirement: Two quiet columns

The reader SHALL show two columns on a wide screen: the list with its search and pills, and the open article. Sources,
folders, labels, adding a source and the settings SHALL be behind a menu button. On a narrow screen the list SHALL
fill it, and an open article SHALL replace the list until the person goes back.

#### Scenario: Choosing a source

- **WHEN** a person opens the menu and chooses a source
- **THEN** the menu closes and the list shows that source's unread articles

#### Scenario: Reading on a phone

- **WHEN** a person opens an article on a 390 px screen
- **THEN** the article fills the screen with a way back to the list

### Requirement: Pills

Above the list a row of pills SHALL switch between unread, all and saved, and list what is talked about when the AI
reads articles for it.

#### Scenario: What is talked about

- **WHEN** a person chooses the pill of an organisation
- **THEN** the list shows the articles about it

### Requirement: The reader in the workbench

Each piece of the reader SHALL have a story, checked for accessibility and against a visual baseline.

#### Scenario: A changed card

- **WHEN** a pull request changes how an article card looks
- **THEN** the visual check fails until its new baselines are committed
