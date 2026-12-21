## ADDED Requirements

### Requirement: Newsletters from the person's mailbox

A signed-in person SHALL be able to connect their own mailbox over IMAP with an address, a server (guessed from the
address when left out), a user and a password. Read SHALL try it before saving it, send the password only over TLS
(port 993, or STARTTLS on any other port), keep the password in the secrets file and never in the database or an
answer, and never change the mailbox: it examines the folder and reads messages without marking them. Connecting and
disconnecting SHALL be done by a person in the app, not with a token, and are closed on the public demo.

#### Scenario: Connect

- **WHEN** a person gives a mailbox with a right password
- **THEN** the mailbox is saved, read at once, and the answer does not contain the password

#### Scenario: Wrong password

- **WHEN** the mail server refuses the password
- **THEN** nothing is saved and the answer says that the password was refused, without repeating it

#### Scenario: With a token

- **WHEN** a token asks to connect or disconnect a mailbox
- **THEN** the server answers 403

#### Scenario: Nothing changes in the mailbox

- **WHEN** Read reads a mailbox
- **THEN** it sends no command that stores flags, moves, copies or deletes messages

### Requirement: Choosing the senders

In the mode `senders`, Read SHALL list who sent newsletters (messages with List-Id or List-Unsubscribe) to the folder
in the last 30 days, with how many a week and the last subject, and keep nothing of other mail. The person SHALL be
able to follow senders, each becoming a source of their own in a folder they choose, whose letters of the last 30 days
are read at once, and to refuse others. In the mode `folder`, every sender of the folder SHALL be followed unless
refused.

#### Scenario: Only newsletters are listed

- **WHEN** the folder holds a letter from a person and newsletters from two senders
- **THEN** the list names the two senders, and nothing of the person's letter is kept

#### Scenario: Follow

- **WHEN** the person follows a sender
- **THEN** its letters of the last 30 days become articles of a source in the chosen folder

### Requirement: Reading the mailbox

Read SHALL read each connected mailbox every 10 minutes and when asked, keep each new letter of a followed sender
once (by its Message-ID) as an article whose markup is cleaned like a fetched article's, and note on the mailbox and
its sources when it was read and what went wrong. Disconnecting SHALL forget the password and the senders and keep
what was read.

#### Scenario: A new letter

- **WHEN** a followed sender sends a new letter and the mailbox is read twice
- **THEN** the letter is one article

#### Scenario: Disconnect

- **WHEN** the person disconnects the mailbox
- **THEN** its password and senders are gone and the articles stay
