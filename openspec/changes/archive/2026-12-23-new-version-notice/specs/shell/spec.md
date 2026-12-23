## ADDED Requirements

### Requirement: A new version is ready

While a person is signed in, a page left open SHALL say when its server has a newer version of the app than the one it
runs, with a button that reloads it. It SHALL ask only its own server: when the person comes back to the page or the
network returns, at most once a minute, and every 15 minutes while the page is in view. It SHALL never reload by itself.
The notice SHALL float at the foot of the window without moving the page, and SHALL wait while there is something to
undo, something just kept to place, or a change not saved yet, and below 1024 px while an article is open. Closed, it SHALL stay away until the version after.

#### Scenario: The server is updated under an open page

- **WHEN** the server is updated while a page is open, and the person comes back to it
- **THEN** the page says that a new version is ready, and Reload opens the new one

#### Scenario: Unsaved changes

- **WHEN** a new version is ready while a person has changes not saved yet in the settings
- **THEN** the notice shows only once they are saved or discarded

#### Scenario: Reading on a phone

- **WHEN** a new version is ready while a person reads an article on a phone
- **THEN** the notice shows when they go back to the list, and covers none of the text

#### Scenario: Closed

- **WHEN** a person closes the notice and comes back later, with the same version on the server
- **THEN** it is not shown again

#### Scenario: No network, or something else answers

- **WHEN** the server cannot be reached, answers with an error, or a network's sign-in page answers in its place
- **THEN** nothing is said about a new version

#### Scenario: The copy for offline

- **WHEN** a page finds that there is a new version, and the person opens Read without a network before reloading
- **THEN** the version on the device opens as before
