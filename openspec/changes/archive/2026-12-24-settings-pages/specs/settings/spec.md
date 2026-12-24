## ADDED Requirements

### Requirement: Connecting something

Settings › Tokens SHALL start from what the person wants to connect: an assistant, the command line, another RSS app or a
script. Once it is made, it SHALL show only the values that one needs, each with a button that copies it, and say that they are
not shown again. Removing one SHALL ask once more.

#### Scenario: The command line

- **WHEN** a person chooses the command line and makes its token
- **THEN** the page shows the `otr login` command with this server's address and the token, ready to copy

### Requirement: What each listening service gives

Settings › Listening SHALL say, for each service, what it gives, where it is then found and whether it is on, before any
field. Setting one up SHALL start from who does it: a provider Read knows fills its address and model, and a server of the
person's asks for them.

#### Scenario: A known provider

- **WHEN** a person sets up podcasts and chooses a provider in the list
- **THEN** its address is not asked, its model is proposed and the key is the one thing left to write

### Requirement: Analyses kept at once

In Settings › AI the switches for the analyses of new articles SHALL be kept as soon as they are touched, without the rest of
the form, and SHALL not work before a model is chosen.

#### Scenario: A switch while the model is being changed

- **WHEN** a person has written another model without saving, and turns on an analysis
- **THEN** the analysis is on with the saved model, and the other model is still there to save
