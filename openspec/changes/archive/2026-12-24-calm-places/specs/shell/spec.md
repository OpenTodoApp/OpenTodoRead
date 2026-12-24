## ADDED Requirements

### Requirement: Explore

The app SHALL have a page at `/explore` for what is beyond the five, to look around in and not to empty: it SHALL count
nothing. It SHALL show one unread article of the last two weeks from a source the person seldom opens, the same all day,
when they follow four sources or more; what is talked about; two unread articles from each folder, from different sources
when it can, with a way to the whole folder; every collection; and every watcher, with a way to a new one. Everything,
the sources and the statistics SHALL be at its top, and Later on a phone. An article opened there SHALL have the whole
window, and going back SHALL give the page back where it was. The API, MCP and `otr` SHALL give the article out of the
ordinary and the shelves.

#### Scenario: A source seldom opened

- **WHEN** a person follows five sources, reads four of them, and opens Explore
- **THEN** the first article is from the fifth, and says that it is out of the ordinary

#### Scenario: Nothing left

- **WHEN** a person has read everything and opens Explore
- **THEN** it says so, and Everything, Sources, the collections and the watchers are still there

#### Scenario: Skipping there

- **WHEN** a person skips an article of a shelf
- **THEN** it leaves, can be had back for a few seconds, and then another takes its place

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for `/api/v1/explore`
- **THEN** the answer is 401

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

## MODIFIED Requirements

### Requirement: Sidebar

On a wide screen the app SHALL show a sidebar with the logo and the app's name at its top, its places
(Today, Later, Memory and Explore), what the person pinned, and the person's account,
the settings and the running version at its foot. On a narrow screen the person's picture or the menu SHALL open the same sidebar as a drawer,
and choosing a place SHALL close it. No place SHALL have a count. Routes and the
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

### Requirement: Phone tab bar

Below 1024 px the app SHALL show a floating bar at the bottom, as OpenTodo's, with Today, Memory and
Explore as icons whose names a screen reader reads, the current one marked, and a round button that opens the search, which also asks the AI when it is set up.
The bar SHALL hide while an article is open and leave room under the content so nothing is hidden behind it. The menu
button at the top of a screen SHALL open the sidebar as a drawer, for what is pinned and the settings.

#### Scenario: Going to the memory

- **WHEN** a person on a phone taps Memory in the bar
- **THEN** the memory is shown and Memory is the marked tab

#### Scenario: Searching from the bar

- **WHEN** a person on a phone taps the round button
- **THEN** the search field shows at the top of the list with the keyboard on it

#### Scenario: Reading hides the bar

- **WHEN** a person on a phone opens an article
- **THEN** the bar is not shown until they go back
