## ADDED Requirements

### Requirement: The iPhone app opens without a network

The iPhone app SHALL keep a copy of the last page of the person's server that it showed, written when the app leaves
the screen and at most once a minute when the page tells it today's five, in the app's own caches with complete file
protection. When the server does not answer, the app SHALL show that copy with its scripts off, and a note at the
bottom that says it is what Read last showed, with "Try again". The copy SHALL be removed when the person signs out and
when they change server.

#### Scenario: On a train

- **WHEN** a person opens the iPhone app without a network, after reading in it before
- **THEN** the page they last saw is shown as it was, with the note and "Try again" at the bottom, and no request is
  made by its scripts

#### Scenario: Never seen

- **WHEN** the server does not answer and the app has no copy
- **THEN** the app says the server can't be reached, with "Try again" and "Change server"

#### Scenario: Signing out

- **WHEN** the person signs out or changes server
- **THEN** the copy is removed
