## ADDED Requirements

### Requirement: The whole archive of a source

A person SHALL be able to ask for the whole archive of a source. It SHALL be off until asked for. In the background, the
reader SHALL then look for the older articles the site still gives: through the older pages of the feed, or else through
the site's map or its page of articles, reading each article from its own page. It SHALL ask a site for one page at a time,
with a pause of at least 5 seconds or the longer one the site asks, SHALL follow its `robots.txt` when it reads the site
beyond its feed, and SHALL wait as long as the site says when it answers that it is too much. Older articles SHALL come in
as read, SHALL NOT notify, count as new for a watcher or enter the five, and one without a date SHALL be left out. The
source's card SHALL say how many articles there are, since when, and whether older ones are still looked for. After too
many failures it SHALL stop and say why, and asking again SHALL go on from there. An agent MAY turn it on or off. On the
public demo it SHALL NOT be offered.

#### Scenario: A blog with older pages

- **WHEN** a person asks for the whole archive of a blog whose feed has 10 articles and older pages with 200 more
- **THEN** the 200 come in as read, the unread stay as they were, and the card says 210 articles and since when

#### Scenario: A feed without older pages

- **WHEN** the feed has no older pages and the site's map names 80 articles like those of the feed
- **THEN** each is read from its own page and comes in with its own date

#### Scenario: The site forbids it

- **WHEN** the site's `robots.txt` forbids those pages
- **THEN** they are not asked for

#### Scenario: The site fails

- **WHEN** the site answers with an error seven times in a row
- **THEN** the search stops, the card says why, and the person can go on from the same page

#### Scenario: A watcher and a source that notifies

- **WHEN** an older article has the words of a watcher, or its source notifies
- **THEN** nothing is notified and the watcher counts nothing new

#### Scenario: Turned off

- **WHEN** the person turns it off for a source with more than 500 articles
- **THEN** the app first says that only the newest 500 stay, with those opened or kept, and nothing older is asked for

#### Scenario: Not signed in, or the demo

- **WHEN** someone not signed in, or a visitor of the public demo, asks for an archive
- **THEN** the server refuses and asks the site for nothing
