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
