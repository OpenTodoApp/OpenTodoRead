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

- **WHEN** a person in the settings on a computer chooses Sources in the sidebar
- **THEN** the sources page is shown and Back leads to the settings again

## ADDED Requirements

### Requirement: The home of the settings

On a wide screen `/settings` SHALL show every section with one line on what it is for, and "Settings" at the top of a
section SHALL lead there.

#### Scenario: Back to the home

- **WHEN** a person reading Settings › AI chooses "Settings" at the top
- **THEN** the address is `/settings` and every section is listed with its line

### Requirement: What an action did

What an action in the settings did SHALL be said at the foot of the window for a few seconds, moving nothing on the page,
and SHALL go when another section opens.

#### Scenario: Changing section

- **WHEN** a person saves in Listening and opens About before the message goes
- **THEN** About shows no message

### Requirement: Moving in and out

Going deeper into the settings SHALL slide the page in and coming back SHALL slide it out, while the sidebar stays. It
SHALL be at once from the keyboard, for who asks for less motion, and where the browser cannot.

#### Scenario: Less motion

- **WHEN** a person whose device asks for less motion opens the settings
- **THEN** they are shown at once
