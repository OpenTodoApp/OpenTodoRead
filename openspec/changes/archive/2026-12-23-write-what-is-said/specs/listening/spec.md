## ADDED Requirements

### Requirement: Writing what is said

When an episode has no published transcript, Read SHALL be able to write one with the speech-to-text service the person set
up, a provider or a server of theirs. It SHALL do so only when asked for that episode, one episode at a time, and SHALL say before
starting how long the episode is when known, where the sound goes and that it may cost money. The transcript SHALL be kept, be
read, searched, highlighted and heard like a published one, say which model wrote it, and be removable. Without a service
nothing else SHALL change. The app, the API, MCP and `otr` SHALL start it, stop it and say how far it got; only the
signed-in person SHALL choose the service. On the public demo there SHALL be none of it.

#### Scenario: Asked for

- **WHEN** a person asks to write what is said in an episode of 54 minutes
- **THEN** Read says that about 54 minutes of sound go to that service, and sends nothing until they confirm

#### Scenario: It stops half way

- **WHEN** the service refuses after 12 minutes, or the person stops it, and they go on later
- **THEN** the first 12 minutes are not sent again

#### Scenario: One at a time

- **WHEN** another episode is asked for while one is being written
- **THEN** it is refused, saying so

#### Scenario: A service that gives no times

- **WHEN** the service answers with words and no times
- **THEN** the sound of an MP3 is sent in short pieces and each keeps the time where it starts; another format has no times

#### Scenario: No service

- **WHEN** no service is set up
- **THEN** the episode's page leads to where one is chosen, and nothing is sent
