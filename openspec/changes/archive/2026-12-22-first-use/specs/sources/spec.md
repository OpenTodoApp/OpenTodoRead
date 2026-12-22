## MODIFIED Requirements

### Requirement: Caring for many sources

The reader SHALL show, for each source a person follows, its articles in each of the last 8 weeks and those the person
opened, its articles and opened in the last 30 days, and its care group: broken when its last fetch failed, quiet when
nothing came in 30 days, never when the person has followed it
for a week, it wrote at least 3 articles in 30 days and none was opened, loved when the person
opened at least 2 and at least 40% of them or gave it more room in the five. A summary SHALL count the sources, the
folders, each care group and the last week. A person SHALL make one change to many sources at once: their folder, how
often they are fetched, their weight in the five, or unfollowing them. All of it SHALL be on the API, the MCP server and
the CLI.

#### Scenario: Sources never read

- **WHEN** a source wrote 20 articles in 30 days and the person opened none
- **THEN** it is in the group "never", and the card says so in a sentence with what the person can do

#### Scenario: Moving many sources

- **WHEN** a person selects 12 sources and moves them to "Notizie"
- **THEN** all 12 are in "Notizie", and one request did it

#### Scenario: Two changes at once

- **WHEN** an agent asks to move sources and change their weight in the same call
- **THEN** the request is refused with a reason

#### Scenario: Just followed

- **WHEN** a person followed a source today and has opened none of its articles
- **THEN** it is not in the group "never"

### Requirement: Seeing a source before following it

Before following an address, the reader SHALL show what it would bring without following it: the feed found, its
description, about how many articles it writes a day, a week, a month or a year and how long each takes to read, its latest articles, the person's folder it
fits by the articles that are alike, and the sites it cites most. Its text SHALL be data and never reach an AI as an
instruction.

#### Scenario: A preview

- **WHEN** a person types the address of a site about whales and already has a folder of sources about nature
- **THEN** they see its latest articles, how much it writes, that it would land in that folder, and the sites it cites,
  and nothing is followed until they choose to

#### Scenario: Not an address

- **WHEN** a person types words that are not an address, or the address of a page without a feed
- **THEN** they read, in their language, what to write instead
