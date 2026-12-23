## ADDED Requirements

### Requirement: Hearing an article

An article SHALL be heard with the device's own voice, in the player of the episodes, with its pause, skips and speed,
where the device has a voice that works on it alone. A voice that sends the text elsewhere SHALL NOT be offered nor used.
It SHALL start at the paragraph the person is at, in a voice of the article's language, which the person can change and
the device keeps. It SHALL say the title and the text, without code. While it is said its paragraph SHALL stand out and
stay in view as an episode's does, and pressing another SHALL go on from there. Its place SHALL be the one of reading. Heard to the end
it SHALL be marked read. It SHALL need no AI, no key and no network, and the public demo SHALL have it.

#### Scenario: From where one is

- **WHEN** a person at the tenth paragraph of an article presses the headphones
- **THEN** the voice starts from the tenth paragraph, and the player shows how far it is

#### Scenario: Read on elsewhere

- **WHEN** a person stops the voice at the twentieth paragraph and opens the article on another device
- **THEN** it opens at the twentieth paragraph

#### Scenario: Only a voice that sends the text away

- **WHEN** the only voices of a browser are remote ones
- **THEN** there are no headphones on articles

#### Scenario: No voice for the language

- **WHEN** the device has voices but none for the article's language
- **THEN** the player says so, and nothing is said

#### Scenario: The whole text comes meanwhile

- **WHEN** the text of an article is replaced by its page's while it is being said
- **THEN** the voice goes on from the same sentence
