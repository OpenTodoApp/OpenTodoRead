## MODIFIED Requirements

### Requirement: Playing an episode

An article whose feed gives it a sound file SHALL have a player that plays it, from any point of it. The sound SHALL
come through the person's own server, only for an article they can read and only when what comes back is sound, from the
addresses a source may be fetched from. A host that answers only with the whole episode, whether or not it says its size,
SHALL not keep a person from moving in it. Nothing of it SHALL be kept on the server. On the public demo there SHALL be no
player.

#### Scenario: From the middle

- **WHEN** a person moves to the middle of an episode
- **THEN** it plays from there, without the server reading what comes before when the host gives parts

#### Scenario: A host that gives no parts

- **WHEN** a person moves in an episode whose host answers every request with the whole of it
- **THEN** it plays from there, as the server passes on only the part asked for

#### Scenario: No end in sight

- **WHEN** a host neither gives parts nor says a size, and the size cannot be counted in 15 seconds
- **THEN** the sound plays as it comes, without moving in it

#### Scenario: Not sound

- **WHEN** the address of an episode answers with a page
- **THEN** the page is not passed on, and the request answers that there is no sound

#### Scenario: Signed out

- **WHEN** someone signed out asks for an episode's sound
- **THEN** the request is refused

#### Scenario: A private address

- **WHEN** a feed gives an address of the local network as its episode
- **THEN** the server does not reach it, unless the owner allows the local network
