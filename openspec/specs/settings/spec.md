# settings Specification

## Purpose
Where the settings are and how they are laid out, as OpenTodo's.

## Requirements

### Requirement: Settings page

The settings SHALL be a page with an address per section, not a dialog. On a wide screen the section list SHALL stay
beside the open section; on a narrow screen the list and each section SHALL be pages of their own with a way back.
Sections for the server SHALL be listed only for its owner.

#### Scenario: Opening a section

- **WHEN** a person chooses Rules in the settings
- **THEN** the address is `/settings/rules` and the rules are shown beside the list

#### Scenario: A member

- **WHEN** a member opens the settings
- **THEN** no Server group is listed

#### Scenario: Reloading

- **WHEN** a person reloads `/settings/ai`
- **THEN** the server answers with the app, which opens the AI section
