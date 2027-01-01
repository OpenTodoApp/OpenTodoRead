## MODIFIED Requirements

### Requirement: By theme, collection or source

The stars SHALL be coloured, named and listed by theme or by collection, or placed in their sources, as the person chooses. By
collection, those in none SHALL be faint, and SHALL have a row of their own. A collection SHALL include those below it.

#### Scenario: What was never filed

- **WHEN** the person looks at the collections and chooses what is in none
- **THEN** only those stars are lit

### Requirement: From everywhere

The API, the MCP tool `article_themes` and `otr galaxy` SHALL give the themes, the articles of each, and the articles
close to a collection that are not in it. The API, the MCP tool `source_map` and `otr galaxy -sources` SHALL give the map of the
sources with all it says of them.

#### Scenario: An agent asks what the person follows

- **WHEN** an agent calls `article_themes`
- **THEN** it gets the themes with their names and counts, the largest first

#### Scenario: An agent asks which sources repeat each other

- **WHEN** an agent calls `source_map`
- **THEN** it gets each source with those that carry the same news and those most like it

## ADDED Requirements

### Requirement: The sources as worlds

By source, each star SHALL be in the world of its source, and the worlds SHALL be near each other the more their articles are about
the same and close to each other; none SHALL cover another. A world SHALL show what its source writes about in the colours of the
themes. The stars SHALL go there and back in sight, unless the person asks for less motion. Sources that are alike SHALL be joined,
and those that carry the same news SHALL stand out. A source with nothing on the map SHALL be there, empty. A source SHALL say what
it writes about, which are most like it, and how many of its articles of the last 30 days were on news another source had too.

#### Scenario: Two sources on the same subject

- **WHEN** two sources write about space and a third about cooking
- **THEN** the two are near each other and joined, and the third is apart

#### Scenario: The same feed twice

- **WHEN** at least a quarter of the articles a source had in 30 days, and no fewer than three, were on news that another had too
- **THEN** the two are named together, with how much they share

### Requirement: What the sources leave thin

The page SHALL name the collections, and the themes of the map, that one or two sources, or none any more, wrote about in the last 90
days; two only for what the person kept or filed. It SHALL also name the subjects of Read's own selections that no source writes
about, judged from the titles of their articles on the server, and only when they are clearly far; these SHALL be out of the map.
Read SHALL NOT claim that anything else is missing, as it cannot know of what none of the sources ever wrote.

#### Scenario: One source for a subject the person keeps

- **WHEN** a collection's articles of the last 90 days and those close to them are nearly all of one source
- **THEN** the page names the collection with that source, and offers to look for more where the web search can be used

#### Scenario: A subject none writes about

- **WHEN** the person chooses a subject out of the map
- **THEN** Read's selection for it opens, and what is followed from there is on the next map

### Requirement: Changing sources from the map

From the map the person SHALL give one source, or many they drew around or touched, another folder or other room in the five, and
SHALL be able to take that back; they SHALL unfollow them after being asked once more.

#### Scenario: A cluster becomes a folder

- **WHEN** the person draws around some sources and chooses a folder
- **THEN** all of them are in it, and it can be undone
