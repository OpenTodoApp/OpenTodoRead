# listening Specification

## Purpose
Podcasts: playing an episode through the person's own server, and going on from where they stopped.

## Requirements

### Requirement: Playing an episode

An article whose feed gives it a sound file SHALL have a player that plays it, from any point of it. The sound SHALL
come through the person's own server, only for an article they can read and only when what comes back is sound, from the
addresses a source may be fetched from. Nothing of it SHALL be kept on the server. On the public demo there SHALL be no
player.

#### Scenario: From the middle

- **WHEN** a person moves to the middle of an episode
- **THEN** it plays from there, without the server reading what comes before

#### Scenario: Not sound

- **WHEN** the address of an episode answers with a page
- **THEN** the page is not passed on, and the request answers that there is no sound

#### Scenario: Signed out

- **WHEN** someone signed out asks for an episode's sound
- **THEN** the request is refused

#### Scenario: A private address

- **WHEN** a feed gives an address of the local network as its episode
- **THEN** the server does not reach it, unless the owner allows the local network

### Requirement: Going on from where one stopped

Read SHALL remember where a person stopped in each episode and SHALL go on from there when they play it again, on any
device. An episode heard to the end SHALL be marked read and SHALL start from the beginning the next time; the last 30
seconds, or the last twentieth of an episode shorter than ten minutes, SHALL count as the end.

#### Scenario: On another device

- **WHEN** a person stops an episode at 31 minutes on the phone and plays it on the computer
- **THEN** it goes on from 31 minutes

#### Scenario: Heard to the end

- **WHEN** an unread episode of an hour is stopped ten seconds before its end
- **THEN** it is read, it is no longer among those half heard, and it would start from the beginning

#### Scenario: Not an episode

- **WHEN** a position is given to an article without sound, or one that is not a number of seconds
- **THEN** it is refused, and nothing changes

### Requirement: How long an episode is

An episode SHALL say how long it is when its feed says so, or once a player has measured it.

#### Scenario: From the feed

- **WHEN** a feed says that an episode lasts 1:02:03
- **THEN** the article says 3723 seconds

### Requirement: Episodes for agents and scripts

The API, MCP and `otr` SHALL list the episodes half heard, with where each continues and how long it is, and SHALL set
where one continues, start it over or mark it heard.

#### Scenario: What was I listening to

- **WHEN** a person runs `otr listen`
- **THEN** each episode half heard is listed with where it continues and how much is left
