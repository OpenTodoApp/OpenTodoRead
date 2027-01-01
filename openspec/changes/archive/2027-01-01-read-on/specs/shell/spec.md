## ADDED Requirements

### Requirement: Counts beside the places
For who has the folders and sources in the sidebar with their counts, Unread SHALL say how many articles are unread, Podcasts how many episodes are
new, and a pinned folder or source its own. Today, the library, the galaxy and Explore SHALL have none. For everyone else the sidebar SHALL have no
number.

#### Scenario: Everything unread
- **WHEN** a person with the counts on, whose app opens on every unread article, skips one
- **THEN** the number beside Unread is one less

#### Scenario: Off
- **WHEN** a person never asked for the counts
- **THEN** no place has a number

## MODIFIED Requirements

### Requirement: Sidebar

On a wide screen the app SHALL show a sidebar with the logo and the app's name at its top, its places
(Today, Podcasts, the library, the galaxy and Explore), what the person pinned, and the person's account
and the settings at its foot. The running version SHALL be in the settings, under About, and not in the sidebar. The logo SHALL open Today, wherever the person is, the settings
and an open article included. On a narrow screen the person's picture or the menu SHALL open the same sidebar as a drawer,
and choosing a place SHALL close it. None of these SHALL have a count, but for who asks for the folders with theirs (see Folders in the sidebar, and Counts beside the places). Everything
else SHALL be reached from Explore, which SHALL then be marked as the current place. The bar at the foot of a phone SHALL have no
galaxy: the library SHALL begin with a door to it there, and be marked as the current place while it is shown.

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

#### Scenario: The galaxy on a computer

- **WHEN** a person on a computer looks for the galaxy
- **THEN** it is in the sidebar, between the library and Explore, from any page

#### Scenario: The galaxy on a phone

- **WHEN** a person opens the library on a phone
- **THEN** a strip of stars under the search opens the galaxy
