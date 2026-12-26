# rss-apps Specification

## Purpose
Reading from the RSS apps a person already has, through the Google Reader API, with a password made for each.

## Requirements

### Requirement: Passwords for other RSS apps

The owner SHALL make a named password for each RSS app in Settings › Connected apps and remove it; it SHALL be shown only when it
is made, with the address and the user name to copy. It SHALL open the Google Reader API and nothing else, and neither
the account's password, nor a session, nor a token SHALL open that API. Capitals, spaces and dashes SHALL NOT matter when
it is typed, nor SHALL the user name. Signing in SHALL allow 10 attempts a minute per address. On the public demo no
password SHALL be made and the API SHALL be closed.

#### Scenario: Signing in

- **WHEN** an app signs in with the address and the password Read showed
- **THEN** it can ask for the sources and articles, and Settings › Connected apps says when the password was last used

#### Scenario: Something else in place of the password

- **WHEN** an app signs in with the account's password, or a token, or nothing
- **THEN** the answer is 401 and says where to make a password

#### Scenario: An app's password somewhere else

- **WHEN** a request to `/api/v1` or `/mcp` carries an app's password
- **THEN** the answer is 401

#### Scenario: Removed

- **WHEN** the owner removes the password
- **THEN** the app's next request is answered with 401

### Requirement: Reading from another RSS app

The server SHALL answer the Google Reader API with the shape of FreshRSS's answers, at `/api/greader.php` and at the root.
It SHALL list the followed sources with their folders, the collections as labels, and articles by source, folder,
collection, read, unread and starred, whole or as ids, in pages. What is new since a time SHALL be what was fetched since
then. An article put off SHALL count as read until it comes back. Images SHALL be at their own addresses, because the app
has no session with Read. An unknown source or stream SHALL be answered with 404.

#### Scenario: What is new

- **WHEN** an app asks for what arrived since its last look, and a source has just published an old article
- **THEN** that article is in the answer

#### Scenario: More than one page

- **WHEN** there are more articles than the app asked for
- **THEN** the answer says how to ask for the next ones, and none is missing or repeated

### Requirement: Changing things from another RSS app

Marking read and unread, starring, labels, and following, renaming, moving and unfollowing sources SHALL change the same
things as in Read. A star SHALL keep the article in the memory. Taking it off SHALL forget it only when the person wrote
nothing on it, highlighted nothing, put it in no route and did not choose its place. A label SHALL be a collection, unless
a folder has that name. Folders SHALL be renamed and removed from an app; collections SHALL NOT.

#### Scenario: A star

- **WHEN** a person stars an article in the app
- **THEN** it is in Read's memory, whole

#### Scenario: A star taken off something annotated

- **WHEN** a person takes the star off an article with a highlight or a note
- **THEN** it stays in the memory, and is starred again when the app next asks

#### Scenario: A collection renamed from the app

- **WHEN** an app asks to rename or remove a collection
- **THEN** the answer is 400 and nothing changes
