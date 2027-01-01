## MODIFIED Requirements

### Requirement: Sidebar

On a wide screen the app SHALL show a sidebar with the logo and the app's name at its top, its places
(Today, Podcasts, the library, the collections, the galaxy and Explore), the front pages the person made with a way to make another, what the person pinned, and the person's account
and the settings at its foot. The running version SHALL be in the settings, under About, and not in the sidebar. The logo SHALL open Today, wherever the person is, the settings
and an open article included. On a narrow screen the person's picture or the menu SHALL open the same sidebar as a drawer,
and choosing a place SHALL close it. None of these SHALL have a count (the folders a person asks for do: see Folders in the sidebar). Everything
else SHALL be reached from Explore, which SHALL then be marked as the current place. The bar at the foot of a phone SHALL have no
galaxy: the library SHALL begin with a door to it there, and be marked as the current place while it is shown. The
collections SHALL have no tab there either: what is kept leads to them, and the library is marked too.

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

#### Scenario: A front page

- **WHEN** a person who made the front page Boats chooses it in the sidebar
- **THEN** the page Boats opens at an address of its own and is marked as the current place

#### Scenario: No front page yet

- **WHEN** a person made none
- **THEN** one quiet entry under the places makes the first
