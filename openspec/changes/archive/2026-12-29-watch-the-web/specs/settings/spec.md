## MODIFIED Requirements

### Requirement: The search engine for new sites

Settings › Search SHALL let the person choose the engine that finds new sites and what a watcher looks for on the web (see `watchers`): Tavily, Brave or Exa with their own key, or their own
SearXNG with its address. It SHALL say what each asks for and link to where its key is given. One press SHALL make a search with it and
keep it only when it answers; otherwise the page SHALL say why. The key SHALL be kept only on the server, apart from the database, and SHALL
never be shown again. No key SHALL come with Read. A search without an engine SHALL ask for one there and then, and go on by
itself once it is connected. Only a person signed in SHALL change it, not a token.

#### Scenario: The first search

- **WHEN** a person without an engine searches a subject, pastes a key and connects
- **THEN** the key is tried and kept, and the search they had asked for starts

#### Scenario: A wrong key

- **WHEN** the engine refuses the key
- **THEN** the page says so, and nothing is kept

#### Scenario: SearXNG without JSON

- **WHEN** the person's SearXNG does not answer in JSON
- **THEN** the page says what to change in its settings

#### Scenario: Disconnecting

- **WHEN** the person disconnects the engine
- **THEN** its key is deleted, and nothing is searched until they connect one, by a watcher either

#### Scenario: Signed out

- **WHEN** a request without a sign-in, or with a token, changes the engine
- **THEN** it is refused
