## REMOVED Requirements

### Requirement: A place to listen

**Reason**: Podcasts have a place of their own; articles read aloud are not among them.
**Migration**: `/listen` opens the podcasts. An article is heard from its own page, as before.

## MODIFIED Requirements

### Requirement: An episode goes on while reading

An episode that plays SHALL go on while the person opens other articles, other pages and the settings, with a player in
view that says which episode it is and how far, pauses it, skips ahead and opens its page. On a computer it SHALL also
skip back, move to any point, change the speed and close. It SHALL cover nothing a person can press, and SHALL be there
only while an episode is in it. The player SHALL step aside while the page
shows, large, the episode that is in it, and come back when that is scrolled away. An episode heard to the end SHALL leave the player.

#### Scenario: Reading something else

- **WHEN** an episode plays and the person opens another article, then the settings
- **THEN** the sound does not stop, and the player stays in view

#### Scenario: Back to the episode

- **WHEN** the person presses the episode's name in the player, on any page
- **THEN** the episode's page opens, and the sound does not stop

#### Scenario: Another episode

- **WHEN** the person plays another episode
- **THEN** it takes the player, and the place in the first one is kept

#### Scenario: On the episode's own page

- **WHEN** a person opens the episode that plays, and then scrolls down to what is said
- **THEN** there is one player at a time: the page's own, then the one at the foot when the page's is out of sight

## ADDED Requirements

### Requirement: Podcasts apart from the articles

The episodes of podcasts SHALL NOT be among the articles: not in Today nor among what it may choose, in the lists over
many sources, in Explore, in the library's lists, nor in the counts of what is unread. Marking all as read SHALL leave
them as they are, except in the list of their own podcast. They SHALL be where the person looks for them by name or put
them: the podcasts' place, their own source, a search, a watcher, a subject, a collection and what is kept. The other RSS apps SHALL
receive them as before. The API, MCP and `otr` SHALL follow the same rule, and SHALL list the episodes when asked for them.

#### Scenario: A new episode

- **WHEN** a followed podcast and a followed blog both publish
- **THEN** the unread list and Today have the blog's article only, and the podcasts' place has the episode

#### Scenario: All read

- **WHEN** a person marks every article as read
- **THEN** the unread episodes are still unread

#### Scenario: Searched

- **WHEN** a person searches in the library a word that an episode has
- **THEN** the episode is found, in a group of its own after the articles

#### Scenario: In another app

- **WHEN** an RSS app connected to Read asks for what is unread
- **THEN** it receives the episodes too

### Requirement: The podcasts' place

The app SHALL have a page at `/podcasts`, without counts, that opens on one episode, with its cover: the one left halfway last within two
weeks, or the newest nobody started. Then SHALL come the others half heard, the podcasts followed by their covers, the new episodes
by the day, those heard among them quieter and marked, and those put off. Each SHALL play from there with one press, from where it was left, and stop with another;
its title SHALL open it. Each SHALL be put off, collected, marked heard or let go from there. The page SHALL have a search
over the episodes alone. A pinned podcast SHALL open its page, and a folder of podcasts alone this place.

#### Scenario: Going on

- **WHEN** a person who stopped an episode at 31:20 opens the page and presses play on it
- **THEN** it plays from 31:20

#### Scenario: Nothing followed

- **WHEN** a person who follows no podcast opens the page
- **THEN** it says what will be there and offers to follow one

#### Scenario: Searching

- **WHEN** a person searches a word there that an article and an episode have
- **THEN** only the episode is found

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for the episodes
- **THEN** the answer is 401

### Requirement: The page of a podcast

Each podcast SHALL have a page at an address of its own, with its cover, what it says of itself and all its episodes,
heard or not, from either end. One press SHALL go on with the one left halfway, or play the first to hear. It SHALL be
pinned, and all its episodes marked heard, from there.

#### Scenario: From the oldest

- **WHEN** a person turns the list of a story told in order and presses listen
- **THEN** the first episode not heard yet plays, and the page opens in that order the next time

#### Scenario: Reloaded

- **WHEN** a person reloads the page of a podcast, or goes back from an episode
- **THEN** the same podcast is shown

### Requirement: Covers

The cover of a podcast and what it says of itself SHALL come from its feed. Covers SHALL come through the person's
server, as the images of articles do, in a small copy where they are small; a picture too large or not readable SHALL be
passed on as it came. A podcast without a cover, or whose cover does not load, SHALL have its initial. An episode without a
picture SHALL have its podcast's.

#### Scenario: No cover

- **WHEN** a feed gives no picture
- **THEN** the podcast is shown with its initial, in every place

#### Scenario: A cover of 3000 pixels

- **WHEN** the page shows the cover of a podcast whose picture is 3000 pixels wide
- **THEN** the device receives a copy at most 640 pixels wide

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for a cover
- **THEN** the request is refused
