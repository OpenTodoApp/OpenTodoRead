## MODIFIED Requirements

### Requirement: The page of a podcast

Each podcast SHALL have a page at an address of its own, with its cover, what it says of itself and all its episodes,
heard or not, from either end. One press SHALL go on with the one left halfway, or play the first to hear. It SHALL be
pinned, and all its episodes marked heard, from there, in one menu. An episode that was heard SHALL be played again from its row, and
no article SHALL be proposed after an episode.

#### Scenario: From the oldest

- **WHEN** a person turns the list of a story told in order and presses listen
- **THEN** the first episode not heard yet plays, and the page opens in that order the next time

#### Scenario: Reloaded

- **WHEN** a person reloads the page of a podcast, or goes back from an episode
- **THEN** the same podcast is shown

#### Scenario: Heard again

- **WHEN** a person presses play on an episode marked heard
- **THEN** it plays
