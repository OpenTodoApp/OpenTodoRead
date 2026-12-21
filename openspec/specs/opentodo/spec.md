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
