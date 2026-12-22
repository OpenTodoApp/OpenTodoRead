# settings Specification

## Purpose
Where the settings are and how they are laid out, as OpenTodo's.

## Requirements

### Requirement: The settings are a page

The settings SHALL be a page with an address per section, not a dialog. On a wide screen the section list SHALL stay
beside the open section; on a narrow screen the list and each section SHALL be pages of their own with a way back.

#### Scenario: Opening a section

- **WHEN** a person chooses Rules in the settings
- **THEN** the address is `/settings/rules` and the rules are shown beside the list

#### Scenario: Reloading

- **WHEN** a person reloads `/settings/ai`
- **THEN** the server answers with the app, which opens the AI section

### Requirement: About the project

Settings › About SHALL show the version the server runs and link to the documentation, the website, the source code,
the issues, the community, and the maintainer's Buy Me a Coffee and GitHub Sponsors pages. The app SHALL load nothing
from those addresses.

#### Scenario: Supporting the project

- **WHEN** a person opens Settings › About
- **THEN** the Buy Me a Coffee and GitHub Sponsors buttons are there, each opening its page in a new tab

### Requirement: Reporting a problem

About SHALL let a person write what went wrong and open it as a new GitHub issue or as an email to the project's
mailbox. The text SHALL end with the version, the browser, the language and whether the device is offline, which the
person can edit or delete. The app SHALL send nothing itself. A text too long for a link SHALL be copied instead, and
the dialog SHALL say so.

#### Scenario: By email

- **WHEN** a person writes "The list jumps" and chooses the email
- **THEN** their mail program opens a message to the mailbox with that subject and the text

#### Scenario: On GitHub

- **WHEN** they choose GitHub
- **THEN** the repository's bug form opens with the text and the version in their fields

### Requirement: Interface language

The app SHALL speak English, Italian and Ukrainian. By default it SHALL use the first supported language of the
device, falling back to English. The person SHALL be able to override that choice in Settings › Account, or return
to the device language. The preference SHALL be stored on that device only. The document language and date/number
formatting SHALL follow the chosen language.

#### Scenario: Ukrainian device

- **WHEN** a person opens Read on a device whose first supported language is Ukrainian
- **THEN** labels, controls and messages are in Ukrainian and the document language is `uk`

#### Scenario: Override

- **WHEN** the person chooses English on a Ukrainian device
- **THEN** the app speaks English after reload, while another device is unaffected

#### Scenario: Intervals

- **WHEN** the interface is Ukrainian and an update interval is 65 minutes
- **THEN** it is described as 65 minutes rather than a fractional number of hours
