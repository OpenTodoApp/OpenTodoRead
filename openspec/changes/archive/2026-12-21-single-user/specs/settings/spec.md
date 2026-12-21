## ADDED Requirements

### Requirement: The settings are a page

The settings SHALL be a page with an address per section, not a dialog. On a wide screen the section list SHALL stay
beside the open section; on a narrow screen the list and each section SHALL be pages of their own with a way back.

#### Scenario: Opening a section

- **WHEN** a person chooses Rules in the settings
- **THEN** the address is `/settings/rules` and the rules are shown beside the list

#### Scenario: Reloading

- **WHEN** a person reloads `/settings/ai`
- **THEN** the server answers with the app, which opens the AI section



## REMOVED Requirements

### Requirement: Settings page

**Reason**: It spoke of other people on the server.
**Migration**: Replaced by "The settings are a page".
