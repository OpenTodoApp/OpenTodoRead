# services Specification

## Purpose
What a person keeps goes by itself to a service of theirs, such as Notion, with their own account, and what they do with it there stays theirs.

## Requirements

### Requirement: Connecting a service

A person SHALL connect Notion with a token of theirs, a folder of a WebDAV server with its address, name and password, and an address
of their own that receives JSON. Each SHALL be tried before it is saved, and a token or password SHALL never be shown again. Connecting
and disconnecting SHALL be done by a person in the app, never by a token, and SHALL be closed on the public demo. Requests SHALL go
only to `api.notion.com` or to the address written, through the outbound rules, and SHALL follow no redirect to another site. Until a
person connects a service, Read SHALL contact none.

#### Scenario: Notion

- **WHEN** a person gives a token Notion accepts and chooses a page
- **THEN** Read makes a database in that page and says in which workspace it is connected

#### Scenario: A token refused

- **WHEN** the service refuses the token or the password
- **THEN** nothing is saved and the answer says what to do

#### Scenario: Signed out

- **WHEN** a request without a sign-in asks for the services
- **THEN** it is answered 401

#### Scenario: An agent cannot send elsewhere

- **WHEN** a token asks to connect a service or to change its address
- **THEN** it is refused, and what is kept goes where it went before

### Requirement: What is kept arrives by itself

What a person keeps SHALL arrive in each connected service within a few minutes, with its title, address, author, source, category,
dates, note and highlights, and a link to it in Read, and SHALL be brought up to date when it changes. The person SHALL choose
whether everything kept goes or only what has a highlight or a note, whether the text of the article goes too, and, when connecting,
whether what they kept before goes as well. Nothing SHALL go twice, even when an answer was lost. A thing the service refuses SHALL be
named with the reason and SHALL NOT hold the others.

#### Scenario: Keeping an article

- **WHEN** a person keeps an article and highlights a passage
- **THEN** within a few minutes the service has it, with the passage

#### Scenario: Only what has a highlight or a note

- **WHEN** the person chose so and keeps an article without either
- **THEN** it does not go, and goes once they highlight something in it

#### Scenario: The service is away

- **WHEN** the service cannot be reached
- **THEN** the person sees so in the settings, and what waited goes when it is back

### Requirement: Nothing of the person's is lost over there

Read SHALL NOT write over a page or a file the person changed in the service: it SHALL only add new highlights at its end. It SHALL
delete nothing there, SHALL NOT make again what the person deleted there, and SHALL leave everything in place when a thing is
forgotten in Read or the service is disconnected. An address of one's own SHALL be told when a thing is forgotten.

#### Scenario: A page the person wrote in

- **WHEN** the person writes in the page in Notion, then highlights another passage in Read
- **THEN** what they wrote is there, and the passage is at the end

#### Scenario: Deleted there

- **WHEN** the person deletes the page in Notion and then changes the article in Read
- **THEN** the page does not come back

### Requirement: The services from elsewhere

What is connected, what went, what waits and what went wrong SHALL be readable, the choices SHALL be changed, and a pass SHALL be
asked for, on the API, over MCP and with `otr services`. None of them SHALL show a token, a password or the whole address of a hook.

#### Scenario: An agent looks

- **WHEN** an agent asks for the services
- **THEN** it reads what is connected and how many things went, and no secret
