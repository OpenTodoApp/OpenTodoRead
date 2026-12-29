## MODIFIED Requirements

### Requirement: Explore

The app SHALL have a page at `/explore` for what is beyond the five, to look around in and not to empty: it SHALL count
nothing. It SHALL open with a line to search the web for new sites (see `sources`), and what is found SHALL take the place of
the rest until the person puts it away, with a way to follow the subject on the whole web (see `watchers`). It SHALL show one unread article of the last two weeks from a source the person seldom opens, the same all day,
when they follow four sources or more; what is talked about; two unread articles from each folder, from different sources
when it can, with a way to the whole folder, and none that a watcher found on the web; every collection; and every watcher, with a way to a new one. Everything,
the sources and the statistics SHALL be at its top. An article opened there SHALL have the whole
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
