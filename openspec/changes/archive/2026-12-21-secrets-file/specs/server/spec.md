## ADDED Requirements

### Requirement: Keys and tokens are kept out of the database

The server SHALL keep the AI's keys, each person's OpenTodo token and its own keys in files under `<data>/secrets/`,
readable only by the server's user (files 0600, folder 0700), and never in the database. At start it SHALL move any
such value an earlier version kept in the database into its file and then remove it from the database. Removing the
AI, unlinking OpenTodo or removing a person SHALL remove the matching keys. No answer, log or export SHALL contain a
key or a token.

#### Scenario: Updating from 0.1.0

- **WHEN** a server that kept the AI's key and OpenTodo tokens in the database starts with this version
- **THEN** the AI and every OpenTodo link keep working, and the database no longer holds a key or a token

#### Scenario: A copy of the database

- **WHEN** someone gets `read.db` without the `secrets` folder
- **THEN** it holds no AI key, no OpenTodo token and no image key

#### Scenario: Unlinking

- **WHEN** a person unlinks OpenTodo, or the owner removes them
- **THEN** their token is removed from `secrets/opentodo.json`
