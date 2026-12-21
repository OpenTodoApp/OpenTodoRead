# reader-look Specification

## Purpose
How the reader looks: the list and the article in large type, as the maintainer chose ("Quiete").

## Requirements

### Requirement: Two quiet columns

The reader SHALL show two columns beside the sidebar on a wide screen: the list with its search, and the open article.
Sources, folders, labels, adding a source and the settings SHALL be in the sidebar (see `shell`). On a narrow screen the
list SHALL fill it, and an open article SHALL replace the list until the person goes back.

#### Scenario: Choosing a source

- **WHEN** a person chooses a source in the sidebar
- **THEN** the list shows that source's unread articles

#### Scenario: Reading on a phone

- **WHEN** a person opens an article on a 390 px screen
- **THEN** the article fills the screen with a way back to the list

### Requirement: Pills

On a narrow screen a row of pills above the list SHALL switch between unread, later, all and saved, and list what is
talked about when the AI reads articles for it. On a wide screen the sidebar holds the same places.

#### Scenario: What is talked about

- **WHEN** a person chooses the pill of an organisation
- **THEN** the list shows the articles about it

### Requirement: The reader in the workbench

Each piece of the reader SHALL have a story, checked for accessibility and against a visual baseline.

#### Scenario: A changed card

- **WHEN** a pull request changes how an article card looks
- **THEN** the visual check fails until its new baselines are committed
