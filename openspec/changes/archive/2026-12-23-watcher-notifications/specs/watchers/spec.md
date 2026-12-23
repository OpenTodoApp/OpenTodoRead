## MODIFIED Requirements

### Requirement: Watchers for agents

The watchers SHALL be listed, added, changed and read through the MCP server and the `otr` command, with the same rules.
An agent SHALL NOT set the address a watcher notifies: only the person does, in the app or the API. An agent MAY turn a
watcher's notifications on or off, since they reach only the devices the person allowed, and SHALL be told which those are.

#### Scenario: From an agent

- **WHEN** an agent calls `watch` with the words "OpenTodo release"
- **THEN** the person's watchers include it, and `watcher_news` lists its new matches

#### Scenario: An agent turns notifications on

- **WHEN** an agent calls `change_watcher` with `notify` true
- **THEN** the watcher notifies the devices the person allowed, and keeps its name, words and address

## ADDED Requirements

### Requirement: Notifications on the person's devices

A watcher SHALL be able to notify the devices the person allowed, through their browsers. This SHALL be off until turned
on for that watcher. Nothing but a watcher SHALL notify, but for a test the person asks for. New matches of a watcher
SHALL make one notification, at most once every 5 minutes, with the watcher's name, the newest article's title and how
many more are new; it SHALL take the place of that watcher's previous one. Articles the person has already looked at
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

### Requirement: Allowing a device

A person SHALL allow each device in the app, on that device, and SHALL be able to see the allowed devices, remove one, and
send a test to the one in use. A device SHALL stop being notified when its sign-in ends or its browser no longer accepts
notifications. A token SHALL NOT allow or remove a device. Where notifications are turned on, Read SHALL say that they
pass through the browser maker's service and what that service sees. A browser that cannot be notified SHALL say why.
The server SHALL send only to the https address that the browser gave, through the same guard as every outbound request,
and what it sends SHALL be encrypted for that browser alone.

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for the devices or adds one
- **THEN** the server answers 401 and keeps nothing

#### Scenario: A private address

- **WHEN** a browser's address is `https://127.0.0.1/x` or is not https, on a server that does not allow private addresses
- **THEN** the server refuses the device with 400

#### Scenario: Signing out

- **WHEN** a person signs out on a device they had allowed
- **THEN** it is no longer notified

#### Scenario: A browser that is gone

- **WHEN** the push service answers that the device no longer exists
- **THEN** the device is removed

### Requirement: Opening what was found

Touching a watcher's notification SHALL open Read on what that watcher found, in the window already open if there is one.
Looking at a watcher SHALL take away its notification on that device.

#### Scenario: Read is closed

- **WHEN** a person touches the notification of the watcher "SQLite" with Read closed
- **THEN** Read opens on what "SQLite" found
