## MODIFIED Requirements

### Requirement: Caring for many sources

The reader SHALL show, for each source a person follows, its articles in each of the last 8 weeks and those the person
opened, its articles and opened in the last 30 days, and its care group: broken when its last fetch failed, quiet when
nothing came in 30 days, never when the person has followed it
for a week, it wrote at least 3 articles in 30 days and none was opened, loved when the person
opened at least 2 and at least 40% of them or gave it more room in the five. A summary SHALL count the sources, the
folders, each care group and the last week. A person SHALL make one change to many sources at once: their folder, how
often they are fetched, their weight in the five, or unfollowing them. The page SHALL name only the care groups that have a source in them, and the boxes to choose several sources SHALL show once
the person asks to select. All of it SHALL be on the API, the MCP server and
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

#### Scenario: All is well

- **WHEN** every source fetches and is read
- **THEN** no group of zero is shown

#### Scenario: Just followed

- **WHEN** a person followed a source today and has opened none of its articles
- **THEN** it is not in the group "never"
