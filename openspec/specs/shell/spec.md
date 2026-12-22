# shell Specification

## Purpose
The app's frame: the sidebar with the logo always in sight, and the drawer on a phone.

## Requirements

### Requirement: Sidebar

On a wide screen the app SHALL show a sidebar with the logo and the app's name at its top, its places in
three groups (Today, Later and Everything; Memory and Routes; Sources and Statistics), then the watchers, what is talked
about, the sources in their folders and the labels, and the person's account,
the settings and the running version at its foot. On a narrow screen the logo SHALL open the same sidebar as a drawer,
and choosing a place SHALL close it. Today SHALL count the five still to decide, and Everything all that is unread.

#### Scenario: The logo is in sight

- **WHEN** a person opens the app on a computer
- **THEN** the logo and the name are at the top of the sidebar, without opening anything

#### Scenario: A source

- **WHEN** a person chooses a source in the sidebar
- **THEN** the list shows that source's unread articles and the source is marked as the current place

#### Scenario: On a phone

- **WHEN** a person taps the logo and then Later
- **THEN** the drawer closes and the list shows the articles put off

### Requirement: Phone tab bar

Below 1024 px the app SHALL show a floating bar at the bottom, as OpenTodo's, with Today, Everything, Memory and
Sources, the current one marked, and a round button that opens the search, which also asks the AI when it is set up.
The bar SHALL hide while an article is open and leave room under the content so nothing is hidden behind it. The logo
SHALL still open the sidebar as a drawer, for watchers, collections and the settings.

#### Scenario: Going to the memory

- **WHEN** a person on a phone taps Memory in the bar
- **THEN** the memory is shown and Memory is the marked tab

#### Scenario: Searching from the bar

- **WHEN** a person on a phone taps the round button
- **THEN** the search field shows at the top of the list with the keyboard on it

#### Scenario: Reading hides the bar

- **WHEN** a person on a phone opens an article
- **THEN** the bar is not shown until they go back

### Requirement: Reading offline

The app SHALL register a service worker that keeps the app's files and the last answer of each reading request, so it
opens and shows the five, the lists and the articles already opened without a network, with a line that says it is the
copy on the device. Writes SHALL need the network. The copy SHALL be deleted when the person signs out or the server
answers that the session is over.

#### Scenario: On a train

- **WHEN** a person opened their five this morning and opens Read again without a network
- **THEN** the five are shown, each opens whole, and a line says this is the copy on the device

#### Scenario: Signing out

- **WHEN** a person signs out
- **THEN** the reading data kept for offline is deleted from the device

### Requirement: Sharing to Read

The installed app SHALL be a share target. A page shared to it SHALL open a sheet with the page and three choices, each
with a line that says what happens: follow its site (the preview of Add a source with the address), what the person
already knows about it (the memory's dossier on its title), and a search of what they follow.

#### Scenario: Following a site from the browser

- **WHEN** a person shares a page of ilpost.it to Read and chooses Follow ilpost.it
- **THEN** Add a source opens with the address and shows the preview before anything is followed

### Requirement: The sidebar's width

On a wide screen a person SHALL be able to change the sidebar's width between 13 and 22.5 rem by dragging its edge, with
the keyboard or with a click, and to fold it to a strip of icons with a button on its edge or `[`. The strip SHALL keep
the search, the destinations and the settings, each with its name for a screen reader and as a tooltip. The choice
SHALL be kept on the device. The drawer on a narrow screen SHALL not change.

#### Scenario: Folding the sidebar

- **WHEN** a person presses `[` and opens Read again later on the same device
- **THEN** the sidebar is a strip of icons both times, and the button on its edge opens it

#### Scenario: Typing a bracket

- **WHEN** a person types `[` in the search field
- **THEN** the character is typed and the sidebar does not change
