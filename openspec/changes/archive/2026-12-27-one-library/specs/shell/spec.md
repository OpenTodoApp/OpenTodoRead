## MODIFIED Requirements

### Requirement: Sidebar

On a wide screen the app SHALL show a sidebar with the logo and the app's name at its top, its places
(Today, Listen, the library and Explore), what the person pinned, and the person's account,
the settings and the running version at its foot. The logo SHALL open Today, wherever the person is, the settings
and an open article included. On a narrow screen the person's picture or the menu SHALL open the same sidebar as a drawer,
and choosing a place SHALL close it. None of these SHALL have a count (the folders a person asks for do: see Folders in the sidebar). The
galaxy SHALL be reached from the library, and everything else from Explore, which SHALL then be marked as the current place.

#### Scenario: The logo is in sight

- **WHEN** a person opens the app on a computer
- **THEN** the logo and the name are at the top of the sidebar, without opening anything

#### Scenario: The logo is the way home

- **WHEN** a person in the settings, on a computer or in the drawer of a phone, chooses the logo
- **THEN** Today is shown, and on the phone the drawer closes

#### Scenario: A source

- **WHEN** a person chooses a pinned source in the sidebar
- **THEN** the list shows that source's articles, those read quieter, and the source is marked as the current place

#### Scenario: On a phone

- **WHEN** a person opens the sidebar and taps Library
- **THEN** the drawer closes and the library shows what they touched last

### Requirement: Phone tab bar

Below 1024 px the app SHALL show a floating bar at the bottom, as OpenTodo's, with Today, Listen,
the library and Explore as icons whose names a screen reader reads, the current one marked, and a round button that opens the library with its search ready, which also asks the AI when it is set up.
The bar SHALL hide while an article is open and leave room under the content so nothing is hidden behind it. The menu
button at the top of a screen SHALL open the sidebar as a drawer, for what is pinned and the settings.

#### Scenario: Going to the memory

- **WHEN** a person on a phone taps the library in the bar
- **THEN** the library is shown and it is the marked tab

#### Scenario: Searching from the bar

- **WHEN** a person on a phone taps the round button
- **THEN** the library shows with the keyboard on its search field

#### Scenario: Reading hides the bar

- **WHEN** a person on a phone opens an article
- **THEN** the bar is not shown until they go back

### Requirement: Pinned places

A person SHALL be able to keep a source, a folder, a collection or a watcher in the sidebar, from the top of its list, and
take it out from there; at most 30, in the order they were pinned. Until they choose, their watchers and folders SHALL
stand in, at most eight. What is gone SHALL leave by itself, and a folder renamed SHALL keep its place. The API, MCP and
`otr` SHALL list the pins and change them.

#### Scenario: Pinning a source

- **WHEN** a person opens a source from Explore and chooses the pin
- **THEN** it is in the sidebar, on every device

#### Scenario: Something found

- **WHEN** a pinned watcher found an article since it was last opened
- **THEN** a dot beside its name says so, without a number

#### Scenario: A place that is not there

- **WHEN** a script pins a folder that no source is in
- **THEN** the answer is 400 and the pins stay as they were

#### Scenario: Signed out

- **WHEN** someone who is not signed in reads or changes the pins
- **THEN** the answer is 401

#### Scenario: Opening a pinned folder

- **WHEN** a person who has read everything in a folder opens it from its pin
- **THEN** its articles are listed, those read quieter, and one action shows only what is unread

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
- **THEN** the sidebar has the four places and what is pinned, without a number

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

### Requirement: Reading offline

The app SHALL open and read without a network, with a line that says it is the copy on the device. It SHALL do the same
when the device has a network but the server does not answer, and the line SHALL say that the server does not. The
sidebar SHALL keep its sources, pins and collections. When the server answers again, by itself and within half a minute,
the line SHALL go and the list SHALL show what is there now. While Read is open
and online it SHALL copy to the device, whole and with their images: the five, what is put off, the 500 things kept
last, and the unread of the last 30 days of the sources read whole as soon as they arrive, at most 300 articles, with
the lists that lead to them. Lists and articles opened on the device SHALL be there too. It SHALL take again only what
changed, hold at most 100 MB of images, and wait with images on a mobile network or when the person saves data, where
the browser says so. What is no longer listed SHALL go after 3 days, and what was only opened after 30.

`GET /api/v1/offline` SHALL say what to copy, most wanted first, with a version that changes with what is read. The
settings SHALL say how many articles are on the device and their size, with a switch, on by default; switching it off
SHALL delete the copy.

An article read or skipped without a network SHALL show as read, and the server SHALL be told when it answers again.
Other writes SHALL need the network. An article that is not on the device SHALL say so. The copy SHALL be deleted when
the person signs out or the server answers that the session is over.

#### Scenario: On a train

- **WHEN** a person had Read open this morning and opens it again without a network
- **THEN** the five are shown, each opens whole with its images, and a line says this is the copy on the device

#### Scenario: The server is away

- **WHEN** a person's phone has a network, their server is off or behind a VPN that is, and they open Read
- **THEN** the copy on the device opens, a line says that the server does not answer, and the menu has their pins

#### Scenario: The server is back

- **WHEN** the server answers again while the person looks at the copy
- **THEN** the line goes and the list is read again, without the person doing anything

#### Scenario: A whole source

- **WHEN** a person chose "as soon as it arrives" for a source whose feed cuts its articles, and later has no network
- **THEN** the source lists its unread articles and each opens whole, with its images

#### Scenario: Kept, never opened here

- **WHEN** a person keeps an article on the computer, opens Read on the phone, and then has no network
- **THEN** the article opens in the memory on the phone, with its highlights and note

#### Scenario: Back online

- **WHEN** a person read three articles without a network and the network comes back
- **THEN** the three are read on the server and on every device

#### Scenario: Not on the device

- **WHEN** a person without a network opens an article that was not copied
- **THEN** they are told that it is not on this device and opens when the network is back

#### Scenario: Switched off

- **WHEN** a person switches off reading without a network on a device
- **THEN** the copy is deleted from that device and nothing is copied ahead, while other devices keep theirs

#### Scenario: Signing out

- **WHEN** a person signs out
- **THEN** the articles and images kept for offline are deleted from the device

#### Scenario: Asked without signing in

- **WHEN** someone who is not signed in asks for `/api/v1/offline`
- **THEN** the answer is 401 and says nothing of what is kept
