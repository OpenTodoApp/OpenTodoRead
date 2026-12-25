## MODIFIED Requirements

### Requirement: Sidebar

On a wide screen the app SHALL show a sidebar with the logo and the app's name at its top, its places
(Today, Listen, Later, Memory and Explore), what the person pinned, and the person's account,
the settings and the running version at its foot. On a narrow screen the person's picture or the menu SHALL open the same sidebar as a drawer,
and choosing a place SHALL close it. None of these SHALL have a count (the folders a person asks for do: see Folders in the sidebar). Routes and the
galaxy SHALL be reached from the memory, and everything else from Explore, which SHALL then be marked as the current place.

#### Scenario: The logo is in sight

- **WHEN** a person opens the app on a computer
- **THEN** the logo and the name are at the top of the sidebar, without opening anything

#### Scenario: A source

- **WHEN** a person chooses a pinned source in the sidebar
- **THEN** the list shows that source's unread articles and the source is marked as the current place

#### Scenario: On a phone

- **WHEN** a person opens the sidebar and taps Later
- **THEN** the drawer closes and the list shows the articles put off

## ADDED Requirements

### Requirement: Folders in the sidebar

A person SHALL be able to have their folders and sources in the sidebar with how many articles are unread in each, by a switch in
Settings › Appearance, through the API, over MCP and with `otr`. It SHALL be off at first, and the same on every device. When it is
on, the sidebar and the drawer SHALL list under what is pinned every folder, then the sources in no folder. An arrow SHALL open a folder to
its sources and close it, without leaving what is shown; the folder of the source that is shown SHALL be open unless the person closes it, and closed it SHALL be marked as the current place in its stead.
Which folders are open SHALL be kept on the device. Choosing a folder or a source SHALL list its unread articles and mark it as the
current place. What has nothing unread SHALL be quieter and without a number. The folders that stand in for the pins SHALL then leave
Pinned; what the person pinned SHALL stay.

#### Scenario: Off, as at first

- **WHEN** a person never touched the switch
- **THEN** the sidebar has the five places and what is pinned, without a number

#### Scenario: Where something is new

- **WHEN** a person turns it on and opens the folder Science with its arrow
- **THEN** each source in Science has its unread count, and the list beside the sidebar is as it was

#### Scenario: Reading

- **WHEN** a person opens an unread article of a source in Science
- **THEN** the counts of the source and of Science are one less

#### Scenario: On a phone

- **WHEN** a person opens the drawer, opens a folder with its arrow and chooses a source
- **THEN** the drawer stays until the source is chosen, and then its unread articles are listed

#### Scenario: Not a yes or no

- **WHEN** a script sends `"sidebarFolders": "maybe"`
- **THEN** the answer is 400 and the sidebar stays as it was

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for the appearance or changes it
- **THEN** the answer is 401
