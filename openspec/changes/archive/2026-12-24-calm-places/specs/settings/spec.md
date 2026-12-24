## MODIFIED Requirements

### Requirement: The settings are a page

The settings SHALL be a page with an address per section, not a dialog. On a wide screen the app's sidebar SHALL stay
beside them, and the section list beside the open section, each scrolling on its own; on a narrow screen the list and
each section SHALL be pages of their own with a way back. The reader SHALL stay as it was under them.

#### Scenario: Opening a section

- **WHEN** a person chooses Rules in the settings
- **THEN** the address is `/settings/rules` and the rules are shown beside the list

#### Scenario: Reloading

- **WHEN** a person reloads `/settings/ai`
- **THEN** the server answers with the app, which opens the AI section

#### Scenario: Leaving by the sidebar

- **WHEN** a person in the settings on a computer chooses Explore in the sidebar
- **THEN** Explore is shown and Back leads to the settings again
