# galaxy Specification

## Purpose
The articles as a map: near each other when they say much the same, in themes with a name, to look around in, find again and let go.

## Requirements

### Requirement: A map of the articles by meaning

Read SHALL show, on a page of its own, everything the person kept and the newest articles of the last year that they follow, at
most 12000, each as a star near those whose vectors are close to its own, whatever their source and language. It SHALL need no AI.
A map SHALL be drawn only when the page or its API is asked for, and again when it is older than ten minutes, from the places of the
one before; the answer SHALL NOT wait for it when there is one already. What the map says of an article SHALL be read when asked.

#### Scenario: The first look

- **WHEN** the person opens the galaxy for the first time
- **THEN** the page says that the map is being drawn, and shows it as soon as it is

#### Scenario: Few articles

- **WHEN** there are fewer than thirty articles with vectors
- **THEN** the page says how many a map takes

#### Scenario: Read since the map was drawn

- **WHEN** an article was read or kept after the map was drawn
- **THEN** its star says so, in the same place

### Requirement: Themes

The stars SHALL be grouped in themes, and the large themes in smaller ones, each named by the words its articles share and those
of other themes do not, those closest in meaning to what it is about first. Each SHALL say how many articles it has, how many are unread and kept, and how many came out in each of the
last eight weeks; the page SHALL mark the themes that this week take twice their usual room.

#### Scenario: A theme that does not interest

- **WHEN** the person marks a theme read
- **THEN** its unread articles are read, except those put off and those kept, and for a few seconds it can be undone

### Requirement: Finding a way in it

The map SHALL be moved and zoomed with a mouse, with fingers and with the keyboard, SHALL show more the closer the look (the names
of the groups, then of the smaller ones, then the articles on cards with their title, source and picture), and SHALL not animate
for who asks for less motion. Zooming in SHALL keep the nearest star in sight. A search SHALL light the stars it is about by words
and by meaning. Choosing a star SHALL show the article and its closest ones, and the way from one to the next SHALL be drawn and go
back step by step; the arrows SHALL go from star to star. Everything the map lets one choose SHALL also be in lists beside it, which
on a phone are a sheet over its foot.

#### Scenario: Back from an article

- **WHEN** the person opens an article from the map and goes back
- **THEN** the map is where they left it

#### Scenario: From one article to the next

- **WHEN** the person chooses one of the closest to an article, then goes back
- **THEN** the map returns to the article before

#### Scenario: From elsewhere in the app

- **WHEN** the person chooses to see an article, a collection or a source in the galaxy
- **THEN** the map opens on it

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

### Requirement: By theme, collection or source

The stars SHALL be coloured, named and listed by theme or by collection, or placed in their sources, as the person chooses. By
collection, those in none SHALL be faint, and SHALL have a row of their own. A collection SHALL include those below it.

#### Scenario: What was never filed

- **WHEN** the person looks at the collections and chooses what is in none
- **THEN** only those stars are lit

### Requirement: Working from the map

From the map the person SHALL do to articles what they do in a list: mark them read, put them off, keep them, skip them, put them in
collections and take them out, one or many at once, without leaving it, and SHALL be able to take the last change back. They SHALL
select articles by drawing around their stars, by a touch on each, or all those of a group or of a search. A theme SHALL become a
collection in one move. What was kept from elsewhere and is no article of a source SHALL NOT be selected.

#### Scenario: Drawing around stars

- **WHEN** the person draws a line around some stars and chooses a collection
- **THEN** those articles are in it, their stars say so, and it can be undone

#### Scenario: Only what is lit

- **WHEN** only what is to read is lit and the person draws around stars
- **THEN** only the lit ones are selected

### Requirement: What is close to a collection

A collection on the map SHALL suggest the articles that are not in it, nor below it, and are tied to at least two that are, those
with the most ties first, at most fifty. They SHALL be added one by one or together. Nothing SHALL be filed without a yes.

#### Scenario: A new article on a subject

- **WHEN** an article close to several in Climate is in no collection
- **THEN** Climate suggests it, and one press puts it there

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
