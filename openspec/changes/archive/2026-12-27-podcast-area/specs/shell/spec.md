## MODIFIED Requirements

### Requirement: Sidebar

On a wide screen the app SHALL show a sidebar with the logo and the app's name at its top, its places
(Today, Podcasts, the library and Explore), what the person pinned, and the person's account
and the settings at its foot. The running version SHALL be in the settings, under About, and not in the sidebar. The logo SHALL open Today, wherever the person is, the settings
and an open article included. On a narrow screen the person's picture or the menu SHALL open the same sidebar as a drawer,
and choosing a place SHALL close it. None of these SHALL have a count (the folders a person asks for do: see Folders in the sidebar). The
galaxy SHALL be reached from the library, and everything else from Explore, which SHALL then be marked as the current place.

#### Scenario: The logo is in sight

- **WHEN** a person opens the app on a computer
- **THEN** the logo and the name are at the top of the sidebar, without opening anything

#### Scenario: The version

- **WHEN** a person looks for the version their server runs
- **THEN** About in the settings says it, and the sidebar ends with their account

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

Below 1024 px the app SHALL show a floating bar at the bottom, as OpenTodo's, with Today, Podcasts,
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
