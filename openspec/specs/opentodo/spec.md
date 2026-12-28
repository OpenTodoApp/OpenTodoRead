# opentodo Specification

## Purpose
What a person decides to read lands among their tasks in their own OpenTodo, in the shape they choose, and what is done
on one side is done on the other.

## Requirements

### Requirement: Link to OpenTodo

A person SHALL be able to link their own OpenTodo with its address and an API token, which the server SHALL try
before saving and SHALL never show again. Linking and unlinking SHALL be done by a person in the app, never by a
token, and SHALL be closed on the public demo. Requests SHALL go only to that address, through the outbound rules.

#### Scenario: A token that works

- **WHEN** a person gives an address and a token that OpenTodo accepts
- **THEN** the link is saved and the answer names the OpenTodo account and its projects

#### Scenario: A token OpenTodo refuses

- **WHEN** OpenTodo answers 401
- **THEN** nothing is saved and the answer says the token was refused

### Requirement: What goes to OpenTodo

The person SHALL choose which moments send an article (put off for later, chosen among the five of today, kept), the
shape (a task per article, or a digest per day or per week whose note is a checklist of links), where links point (the
article in Read or the original), the project and the labels. An article SHALL be sent at most once. A task per article
SHALL take its due date from when the article comes back, and SHALL carry an origin naming the article. An article SHALL
also be sent by hand, whatever the moments, through the app, the API, MCP and the CLI.

#### Scenario: Put off for later

- **WHEN** the moments include later and the person puts an article off until Saturday
- **THEN** a task with the article's title, its link and Saturday as due date is created in the chosen project

#### Scenario: A digest

- **WHEN** the shape is a digest per day and three articles are sent on one day
- **THEN** one task for that day holds the three as a checklist of links

### Requirement: Done on one side, done on the other

When the person chooses it, a task completed in OpenTodo SHALL mark its article read in Read, and an item ticked in a
digest SHALL mark its article read; when the person chooses it, reading an article in Read SHALL complete its task, or
tick its item in the digest, and a digest SHALL complete when all its articles are read. The server SHALL look at least
every five minutes, and at once after a change in Read. The latest passages in both directions SHALL be shown.

#### Scenario: Done in OpenTodo

- **WHEN** the person completes the task of an article in OpenTodo
- **THEN** at the next pass the article is read in Read and the passage is listed

#### Scenario: Read in Read

- **WHEN** the person reads an article whose task is open
- **THEN** the task is completed in OpenTodo

### Requirement: The person's other apps

A linked Read SHALL put its own address on the person's list of apps in OpenTodo when it is linked, when its address
changes and once a day, and SHALL take it off when it is unlinked or linked to another account. It SHALL read the list
while it is linked and SHALL keep the last one it received, to show it when OpenTodo does not answer. It SHALL NOT put an
address it does not know. An OpenTodo that has no such list SHALL be the only app shown, at the address of the link.
Neither linking nor unlinking SHALL fail because of the list. Only http and https addresses without credentials, a query
or a fragment SHALL be shown.

#### Scenario: Linking

- **WHEN** a person who runs OpenTodo Family links Read to the same OpenTodo
- **THEN** Read is on the list in OpenTodo, and Read shows OpenTodo and OpenTodo Family

#### Scenario: OpenTodo does not answer

- **WHEN** a person opens Read while OpenTodo is down
- **THEN** Read shows the apps of the last list it received

#### Scenario: An OpenTodo without the list

- **WHEN** Read is linked to an OpenTodo from before the list
- **THEN** Read shows OpenTodo alone, and the rest of the link works as before

#### Scenario: Unlinking

- **WHEN** a person unlinks OpenTodo, whether it answers or not
- **THEN** Read is unlinked and shows no other app, and is off the list if OpenTodo answered
