## MODIFIED Requirements

### Requirement: Sidebar

On a wide screen the app SHALL show a sidebar with the logo and the app's name at its top, its places
(Today, Podcasts, the library, the collections, the galaxy, the tables and Explore), the front pages the person made with a way to make another, what the person pinned, and the person's account
and the settings at its foot. The running version SHALL be in the settings, under About, and not in the sidebar. The logo SHALL open Today, wherever the person is, the settings
and an open article included. On a narrow screen the person's picture or the menu SHALL open the same sidebar as a drawer,
and choosing a place SHALL close it. None of these SHALL have a count (the folders a person asks for do: see Folders in the sidebar). Everything
else SHALL be reached from Explore, which SHALL then be marked as the current place. The bar at the foot of a phone SHALL have no
galaxy: the library SHALL begin with a door to it there, and be marked as the current place while it is shown. The
collections SHALL have no tab there either: what is kept leads to them, and the library is marked too. Nor SHALL the tables, which the drawer has.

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

#### Scenario: The tables

- **WHEN** a person looks for their tables
- **THEN** they are in the sidebar, under the galaxy, and in the drawer of a phone

#### Scenario: A front page

- **WHEN** a person who made the front page Boats chooses it in the sidebar
- **THEN** the page Boats opens at an address of its own and is marked as the current place

#### Scenario: No front page yet

- **WHEN** a person made none
- **THEN** one quiet entry under the places makes the first

### Requirement: Explore

The app SHALL have a page at `/explore` for what is beyond the five, to look around in and not to empty: it SHALL count
nothing. It SHALL open with a line to search the web for new sites (see `sources`), and what is found SHALL take the place of
the rest until the person puts it away, with a way to follow the subject on the whole web (see `watchers`). It SHALL show one unread article of the last two weeks from a source the person seldom opens, the same all day,
when they follow four sources or more; what is talked about; two unread articles from each folder, from different sources
when it can, with a way to the whole folder, and none that a watcher found on the web; every collection; and every watcher, with a way to a new one. Everything,
the sources, the atlas and the statistics SHALL be at its top. An article opened there SHALL have the whole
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

#### Scenario: Back from an article

- **WHEN** a person searches, goes to another place of the app and comes back to Explore
- **THEN** what was found is still there

#### Scenario: Following a subject

- **WHEN** a person has searched "physics" and chooses to follow the subject on the whole web
- **THEN** a new watcher of "physics" that looks on the web is ready to be saved

#### Scenario: The atlas

- **WHEN** a person looks for the atlas, on a computer or a phone
- **THEN** it is at the top of Explore, and Explore is marked as the current place while it is shown
