## MODIFIED Requirements

### Requirement: Sidebar

On a wide screen the app SHALL show a sidebar with the logo and the app's name at its top, its places
(Today, Listen, Later, Memory and Explore), what the person pinned, and the person's account,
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

Below 1024 px the app SHALL show a floating bar at the bottom, as OpenTodo's, with Today, Listen,
Later, Memory and Explore as icons whose names a screen reader reads, the current one marked, and a round button that opens the search, which also asks the AI when it is set up.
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
