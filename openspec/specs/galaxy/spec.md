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
of other themes do not. Each SHALL say how many articles it has, how many are unread and kept, and how many came out in each of the
last eight weeks; the page SHALL mark the themes that this week take twice their usual room.

#### Scenario: A theme that does not interest

- **WHEN** the person marks a theme read
- **THEN** its unread articles are read, except those put off and those kept, and for a few seconds it can be undone

### Requirement: Finding a way in it

The map SHALL be moved and zoomed with a mouse, with fingers and with the keyboard, SHALL show more names the closer the look,
and SHALL not animate for who asks for less motion. A search SHALL light the stars it is about by words and by meaning. Choosing a
star SHALL show the article and its closest ones. Everything the map lets one choose SHALL also be in lists beside it.

#### Scenario: Back from an article

- **WHEN** the person opens an article from the map and goes back
- **THEN** the map is where they left it

### Requirement: From everywhere

The API, the MCP tool `article_themes` and `otr galaxy` SHALL give the themes and the articles of each.

#### Scenario: An agent asks what the person follows

- **WHEN** an agent calls `article_themes`
- **THEN** it gets the themes with their names and counts, the largest first
