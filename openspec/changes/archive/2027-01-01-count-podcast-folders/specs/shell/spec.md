## MODIFIED Requirements

### Requirement: Folders in the sidebar

A person SHALL be able to have their folders and sources in the sidebar with how many articles are unread in each, by a switch in
Settings › Appearance, through the API, over MCP and with `otr`. It SHALL be off at first, and the same on every device. When it is
on, the sidebar and the drawer SHALL list under what is pinned every folder, then the sources in no folder. An arrow SHALL open a folder to
its sources and close it, without leaving what is shown; the folder of the source that is shown SHALL be open unless the person closes it, and closed it SHALL be marked as the current place in its stead.
Which folders are open SHALL be kept on the device. Choosing a folder or a source SHALL list its unread articles and mark it as the
current place. A folder of podcasts alone SHALL say how many of its episodes are not heard, in the tree and when pinned; a source in it with nothing yet SHALL not change that. A folder with articles too SHALL say how many articles are unread. What has nothing unread SHALL be quieter and without a number. The folders that stand in for the pins SHALL then leave
Pinned; what the person pinned SHALL stay.

#### Scenario: Off, as at first

- **WHEN** a person never touched the switch
- **THEN** the sidebar has the four places and what is pinned, without a number

#### Scenario: Where something is new

- **WHEN** a person turns it on and opens the folder Science with its arrow
- **THEN** each source in Science has its unread count, and the list beside the sidebar is as it was

#### Scenario: A folder of podcasts

- **WHEN** a person has two podcasts with 500 and 13 episodes not heard in the folder Podcasts, and a source with nothing yet
- **THEN** Podcasts says 513, in the tree and when pinned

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
