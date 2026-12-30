## MODIFIED Requirements

### Requirement: Notifications on the person's devices

A watcher SHALL be able to notify the devices the person allowed. This SHALL be off until turned
on for that watcher. Nothing but a watcher or a source SHALL notify, but for a test the person asks for. New matches of a watcher
SHALL make one notification, at most once every 5 minutes, with the watcher's name, the newest article's title and how
many more are new; it SHALL take the place of that watcher's previous one, quietly within an hour of it and as a new one
after that, where the browser can. Articles the person has already looked at
SHALL NOT be notified. A watcher that begins to tell, an address or devices, SHALL tell only what it finds from then on.
On the public demo a watcher SHALL NOT notify.

#### Scenario: Several finds

- **WHEN** a watcher that notifies finds 3 articles in one fetch
- **THEN** each allowed device gets one notification, with the title of one and "+2"

#### Scenario: Turned on for an old watcher

- **WHEN** a person turns notifications on for a watcher that found 40 articles before
- **THEN** none of the 40 is notified

#### Scenario: Already seen

- **WHEN** a watcher finds an article and the person opens the watcher before it notifies
- **THEN** no notification is sent

#### Scenario: Off

- **WHEN** a watcher without notifications finds an article
- **THEN** no device is notified

#### Scenario: The last one is still there from yesterday

- **WHEN** a watcher finds an article while its notification of yesterday is still in the device's list
- **THEN** the new one takes its place and is shown as new

### Requirement: Opening what was found

Touching a watcher's notification SHALL open Read on what that watcher found, and touching a source's on its article, or on
the source when it stands for several, in the window already open if there is one.
Looking at a watcher SHALL take away its notification on that device.

#### Scenario: Read is closed

- **WHEN** a person touches the notification of the watcher "SQLite" with Read closed
- **THEN** Read opens on what "SQLite" found

#### Scenario: An article of a source

- **WHEN** a person touches the notification of an article
- **THEN** Read opens that article

## ADDED Requirements

### Requirement: Sources that notify

A person SHALL be able to have a source notify every new article to the devices they allowed. This SHALL be off until turned
on for that source, and SHALL tell only what arrives from then on. Each article SHALL make one notification, with the
source's name and the article's title; more than 3 that arrive together SHALL make one, with the newest title and how many
more. An article that is not among the unread, because a rule marked it read, a mute hides it or the person read it, SHALL
NOT be notified. An agent MAY turn a source's notifications on or off, as a watcher's. On the public demo a source SHALL
NOT notify.

#### Scenario: A new article

- **WHEN** a source that notifies brings 2 articles
- **THEN** each allowed device gets 2 notifications, one for each

#### Scenario: Many at once

- **WHEN** a source that notifies brings 12 articles in one fetch
- **THEN** each allowed device gets one, with the newest title and "+11"

#### Scenario: Turned on

- **WHEN** a person turns notifications on for a source with 40 articles, or for one just followed and not fetched yet
- **THEN** none of those already in its feed is notified

#### Scenario: A muted subject

- **WHEN** a source that notifies brings an article on a subject the person muted
- **THEN** no device is notified

#### Scenario: Signed out

- **WHEN** someone who is not signed in changes whether a source notifies
- **THEN** the server answers 401 and changes nothing
