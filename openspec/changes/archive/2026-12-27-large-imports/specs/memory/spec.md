## ADDED Requirements

### Requirement: Bringing in a large file

A signed-in person SHALL be able to bring in a file of up to 500 MB from the app and the CLI also when what is in front of the server
takes only small requests, with nothing to set and no other address to use. They SHALL see how much of a large file has been sent. A part that does not
arrive SHALL be sent again without sending the rest again. A file SHALL be sent once to be seen and brought in.
Bringing it in SHALL NOT fail when it takes longer than what is in front of the server waits for an answer.

What was sent SHALL be on the server for a short time only, and SHALL NOT stay after it was brought in or after a restart.

When something in front of the server refuses a file or answers in its place, the app SHALL say so, and SHALL NOT say that the server cannot be reached.

#### Scenario: Behind a proxy with a limit

- **WHEN** a person chooses a library of 215 MB and the proxy of their server takes requests of up to 100 MB
- **THEN** they see how much has been sent, then what is in it, and can bring it in

#### Scenario: A part is lost

- **WHEN** the connection drops for a moment while a file is sent
- **THEN** it goes on from there

#### Scenario: Longer than a proxy waits

- **WHEN** bringing in a library takes the server several minutes
- **THEN** the app waits for it, and says what was brought in

#### Scenario: Refused all the same

- **WHEN** what is in front of the server refuses even a small part
- **THEN** the app says that it was refused for its size before it reached Read

#### Scenario: Left for later

- **WHEN** what was sent is no longer on the server when the person says to bring it in
- **THEN** the app sends it again by itself

#### Scenario: A part out of place

- **WHEN** a program sends a part that would leave a hole in the file
- **THEN** the server answers 409 and the file stays as it was

#### Scenario: Signed out

- **WHEN** someone signed out sends a part of a file
- **THEN** the server answers 401
