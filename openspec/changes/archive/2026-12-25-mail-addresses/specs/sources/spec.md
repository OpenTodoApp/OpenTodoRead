## ADDED Requirements

### Requirement: Letters sent to an address of the person's

A person with a connected mailbox SHALL be able to give Read up to 20 addresses of their own, with any name, each for newsletters
or for Later. Read SHALL know a letter by the whole address it was sent to, with nothing to set up at the mail provider. At an
address for newsletters each newsletter SHALL become a source by itself unless refused, and any other letter SHALL go to Later. At
an address for Later each letter SHALL become an article in Later, cleaned like a fetched one, and its PDF and EPUB files, at most
10, documents. What was sent to a new address in the last 30 days SHALL be read at once. Changing the addresses SHALL be done by a
person in the app, not with a token, and is closed on the public demo. Read reaches only the mail server the person connected.

#### Scenario: A newsletter by itself

- **WHEN** a newsletter arrives that was sent to the person's address for newsletters
- **THEN** its sender is a source and the letter its article, with nothing to choose

#### Scenario: A letter that asks to confirm

- **WHEN** a letter without the signs of a newsletter is sent to that address
- **THEN** it is in Later, and its sender is not a source

#### Scenario: A forwarded letter with a book

- **WHEN** the person forwards a letter with an EPUB to their address for Later, and the mailbox is read twice
- **THEN** Later has the letter once and the book once

#### Scenario: A file that cannot be read

- **WHEN** a letter for Later brings a damaged or locked file
- **THEN** the letter is kept without it

#### Scenario: A longer address

- **WHEN** a letter was sent to an address that only contains the person's
- **THEN** it is not taken for theirs

#### Scenario: Unfollowed

- **WHEN** the person unfollows a newsletter that came in by itself, and it writes again
- **THEN** it is not followed again

#### Scenario: Not an address

- **WHEN** the person writes something that is not an address, or the same one twice
- **THEN** nothing is saved and they read what to write

#### Scenario: Signed out or with a token

- **WHEN** the addresses are changed without signing in, or with a token
- **THEN** the server answers 401, or 403, and nothing changes

## MODIFIED Requirements

### Requirement: Choosing the senders

In the mode `senders`, Read SHALL list who sent newsletters (messages with List-Id or List-Unsubscribe) to the folder
in the last 30 days, with how many a week and the last subject, and keep nothing of other mail
unless it was sent to an address the person gave Read. The person SHALL be
able to follow senders, each becoming a source of their own in a folder they choose, whose letters of the last 30 days
are read at once, and to refuse others. In the mode `folder`, every sender of the folder SHALL be followed unless
refused. Unfollowing a sender SHALL count as refusing it.

#### Scenario: Only newsletters are listed

- **WHEN** the folder holds a letter from a person and newsletters from two senders
- **THEN** the list names the two senders, and nothing of the person's letter is kept

#### Scenario: Follow

- **WHEN** the person follows a sender
- **THEN** its letters of the last 30 days become articles of a source in the chosen folder

### Requirement: Reading the mailbox

Read SHALL read each connected mailbox every 10 minutes and when asked, keep each new letter of a followed sender
once (by its Message-ID) as an article whose markup is cleaned like a fetched article's, and note on the mailbox and
its sources when it was read and what went wrong. Disconnecting SHALL forget the password, the addresses and the senders and
keep what was read. A letter that could not be read for a problem on the way SHALL be read the next time.

#### Scenario: A new letter

- **WHEN** a followed sender sends a new letter and the mailbox is read twice
- **THEN** the letter is one article

#### Scenario: Disconnect

- **WHEN** the person disconnects the mailbox
- **THEN** its password, addresses and senders are gone and the articles stay
