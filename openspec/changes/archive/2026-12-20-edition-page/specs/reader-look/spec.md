## ADDED Requirements

### Requirement: The edition page

The reader SHALL show the edition as a page of its own: on a wide screen beside the list whenever no article is open,
on a narrow screen from a pill before Unread. Each story SHALL show its sources and unfold their headlines. The page
SHALL end with a way to finish the edition.

#### Scenario: A story with three sources

- **WHEN** a news is covered by three sources the person follows
- **THEN** the page shows it once, with its source "and 2 other sources", and unfolds their headlines on request

#### Scenario: Finishing on a phone

- **WHEN** a person opens the edition from its pill and chooses Done
- **THEN** its articles are marked read and the page says the edition is finished
