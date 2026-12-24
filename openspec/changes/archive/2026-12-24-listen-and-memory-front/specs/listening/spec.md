## ADDED Requirements

### Requirement: A place to listen

The app SHALL have a page at `/listen` for what can be heard, without counts: the episode left halfway last, within two
weeks, with how far it is and the way on, until it is in the player; the others half heard; the unread episodes nobody started; the articles of today not read yet, where the
device or a voice the person set up can say them. Each SHALL play from there with one
press and stop with another, and its title SHALL open it. Letting the first one go SHALL forget its place. The API, MCP
and `otr` SHALL list the new episodes, as they do those half heard.

#### Scenario: Going on

- **WHEN** a person who stopped an episode at 31:20 opens the page and chooses to go on
- **THEN** it plays from 31:20

#### Scenario: Started

- **WHEN** a person starts a new episode
- **THEN** it is not among the new ones any more, in the app, in `otr listen -unread` and for an agent

#### Scenario: Nothing to hear

- **WHEN** a person who follows no podcast opens the page on a device without a voice
- **THEN** it says what will be there and offers to add a source

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for the new episodes
- **THEN** the answer is 401
