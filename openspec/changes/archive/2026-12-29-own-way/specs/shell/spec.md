## ADDED Requirements

### Requirement: The person's own order of folders and sources

A person SHALL put the folders, the sources in each and the sources in none in an order of their own: by dragging with a mouse,
with Alt and an arrow on the one they are on, and with buttons that a finger reaches; also through the API, over MCP and with `otr`. A
source SHALL go into the folder it is put in or on, and out of it. The sources in no folder SHALL stay last. The order SHALL be the same on every
device and wherever the sources are listed. What was never moved, and a source followed later, SHALL come after what was, by name. The
person SHALL be able to go back to the order by name.

#### Scenario: Into a folder

- **WHEN** a person drags a source on a folder
- **THEN** the source is the last of that folder, on every device

#### Scenario: Past the end of a folder

- **WHEN** a person moves the last source of a folder one step down
- **THEN** it is the first of the next folder, or of the sources in none

#### Scenario: One not followed

- **WHEN** a script names a source the person does not follow
- **THEN** the answer is 404 and nothing moves

### Requirement: Opening on what is unread

A person SHALL choose whether the app opens on Today, as at first, or on every unread article from every source by date. In the second case
the first place in the sidebar, in the phone's bar and in the command bar SHALL be that list, under its own name, and the five of today
SHALL neither be shown nor asked for by the app. It SHALL be the same on every device, through the API, over MCP and with `otr`.

#### Scenario: Without the five

- **WHEN** a person turns off "Open on the five of today" and opens the app
- **THEN** it shows every unread article from the newest, and can be turned to the oldest
