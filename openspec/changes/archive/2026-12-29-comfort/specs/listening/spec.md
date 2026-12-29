## MODIFIED Requirements

### Requirement: An episode goes on while reading

An episode that plays SHALL go on while the person opens other articles, other pages and the settings, with a player in
view that says which episode it is and how far, pauses it, skips ahead and opens its page. On a computer it SHALL also
skip back, move to any point, change the speed and close. It SHALL cover nothing a person can press, and SHALL be there
only while an episode is in it. The player SHALL step aside while the page
shows, large, the episode that is in it, and come back when that is scrolled away. An episode heard to the end SHALL leave the player.
On a phone, while a person reads on in an article and its bar leaves, what plays SHALL go down into that room and what is
paused SHALL leave with the bar, back when the bar is. The last episode, brought back when the app opens, SHALL
lie over no page of a phone before it is played: the podcasts' page SHALL open on it.

#### Scenario: Reading something else

- **WHEN** an episode plays and the person opens another article, then the settings
- **THEN** the sound does not stop, and the player stays in view

#### Scenario: Back to the episode

- **WHEN** the person presses the episode's name in the player, on any page
- **THEN** the episode's page opens, and the sound does not stop

#### Scenario: Paused, and reading on a phone

- **WHEN** a person pauses an episode, opens an article on a phone and scrolls down
- **THEN** nothing lies over the text, and scrolling up brings the player back

#### Scenario: Another episode

- **WHEN** the person plays another episode
- **THEN** it takes the player, and the place in the first one is kept

#### Scenario: On the episode's own page

- **WHEN** a person opens the episode that plays, and then scrolls down to what is said
- **THEN** there is one player at a time: the page's own, then the one at the foot when the page's is out of sight

#### Scenario: An episode from yesterday, on a phone

- **WHEN** a person opens Read on a phone with an episode half heard the day before
- **THEN** nothing lies over the page, and Podcasts opens on that episode, ready to go on from its place
