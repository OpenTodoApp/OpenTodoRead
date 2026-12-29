## ADDED Requirements

### Requirement: Done with an episode

A person SHALL be able to say that they heard an episode, wherever they stopped in it, from the podcasts' place, from
the episode's own page and from its actions in any list, always by the same name. It SHALL leave at once the podcasts' place,
the player and what is lined up, SHALL be read and SHALL start from the beginning the next time. It SHALL be undone for a while,
with the place where it was left. Of one that is heard, the same action SHALL say that it is not.

#### Scenario: Sent away halfway

- **WHEN** a person marks heard the episode at the top of the podcasts' place, left at 31 minutes
- **THEN** the next one takes its place, and it is not there when the page is opened again

#### Scenario: From its own page

- **WHEN** a person marks an open episode heard
- **THEN** they are back where they opened it from, and it can be undone

#### Scenario: Marked read elsewhere

- **WHEN** an episode left halfway is marked read by the API, an agent or another app
- **THEN** it is no longer among those half heard

#### Scenario: Undone

- **WHEN** the person undoes it
- **THEN** the episode is back, and goes on from 31 minutes

## MODIFIED Requirements

### Requirement: Episodes for agents and scripts

The API, MCP and `otr` SHALL list the episodes half heard and not marked read, with where each continues and how long it is, and SHALL set
where one continues, start it over or mark it heard.

#### Scenario: What was I listening to

- **WHEN** a person runs `otr listen`
- **THEN** each episode half heard is listed with where it continues and how much is left

### Requirement: The podcasts' place

The app SHALL have a page at `/podcasts`, without counts, that opens on one episode, with its cover: the one left halfway last within two
weeks, or the newest nobody started. Then SHALL come the others half heard, the podcasts followed by their covers, the new episodes
by the day, and those put off. Each SHALL play from there with one press, from where it was left, and stop with another;
its title SHALL open it. The first SHALL have there the whole player of its own page. Each SHALL be put off, collected or
marked heard from there. An episode that is heard SHALL not be on the page. The page SHALL have a search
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

#### Scenario: Moving in the first episode

- **WHEN** the first episode of the page plays and the person wants to skip ahead or change the speed
- **THEN** they do it there, without opening the episode
