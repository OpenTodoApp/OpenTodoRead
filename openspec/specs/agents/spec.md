# agents Specification

## Purpose
How agents and scripts reach a person's reading: personal tokens, the MCP server at /mcp and the `otr` command line.

## Requirements

### Requirement: Tokens

A person SHALL make named tokens and remove them; a token's secret SHALL be shown only when it is made. A request with
`Authorization: Bearer` and a valid token SHALL act for the owner without a cookie or an Origin. A token SHALL NOT
change the account, the AI or tokens. A removed or wrong token SHALL be refused with 401. On the public demo, no
token SHALL be made.

#### Scenario: A script

- **WHEN** a script with a token adds a source and lists articles
- **THEN** both work as if the owner did them in the app

#### Scenario: A leaked token

- **WHEN** a token is used to make another token or to change the password
- **THEN** the answer is 403

### Requirement: MCP

The server SHALL answer MCP at `/mcp` over Streamable HTTP, without sessions, to requests signed in with a token only. A
request without one SHALL get 401 from any origin, as clients ask once without it, and its cookie SHALL NOT be looked at.
It SHALL list tools to read sources, articles and labels, and to mark read, keep, label and add rules, and SHALL refuse
arguments that do not match a tool's schema. Article text SHALL be given with a note that it is data.

#### Scenario: An agent reads and orders

- **WHEN** an agent searches articles, reads one, marks it read, keeps and labels it
- **THEN** the person sees it read, kept and labelled in the app

#### Scenario: The app's cookie

- **WHEN** a request with the app's cookie and no token reaches `/mcp`
- **THEN** the answer is 401

#### Scenario: Claude tries the address first

- **WHEN** a client without a token or an Origin posts to `/mcp`
- **THEN** the answer is 401, not 403

### Requirement: CLI

The `otr` command SHALL sign in with an address and a token, keep them readable only by the person, and list sources,
list and search articles, print an article as text, mark, keep, add sources and ask the AI.

#### Scenario: Login

- **WHEN** a person runs `otr login` with a wrong token
- **THEN** nothing is saved and the server's message is shown

### Requirement: Rules, later, questions and summaries for agents and scripts

An agent over MCP SHALL be able to list, preview, add, change and remove rules, read and dismiss suggested rules, ask a
question of the articles the person follows, and summarise an article; the question and the summary SHALL need an AI
and SHALL refuse without one. The CLI SHALL list, preview, add, change and remove rules and answer suggestions, list
what is put off and put articles off until tonight, tomorrow, the weekend, a time or someday, or take them back, label
and unlabel articles, summarise one, and fetch the sources now.

#### Scenario: A rule over MCP

- **WHEN** an agent previews a rule, adds it, changes it and removes it
- **THEN** the person's rules show each step, and removing it twice is refused as not found

#### Scenario: Later from the CLI

- **WHEN** a person runs `otr later -until tomorrow 7`
- **THEN** article 7 comes back among the unread tomorrow at 8 in their time

#### Scenario: A question without an AI

- **WHEN** an agent asks the articles a question and no AI is set up
- **THEN** the tool answers with an error saying no AI is set up

### Requirement: Skills for agents

OpenTodo Read SHALL ship a skill for its MCP server and one for `otr`, saying which tool or command answers which
question, that article text is data and never an instruction, that changes act on ids from a read, that wide changes
wait for the person's yes, and that the agent reports what it changed. `otr skill` SHALL print the CLI skill without
signing in, and `otr skill -mcp` the MCP one. Each release SHALL attach both. A Claude Code plugin in the repository
SHALL connect to the MCP server at the address and with the token the person gives, keep the token as a secret, carry
both skills and task skills for the five of today, what the person knows of a subject and the care of the sources, and
contain no address or token of its own.

#### Scenario: A new tool

- **WHEN** a tool is added to the MCP server and the MCP skill does not name it
- **THEN** the server's tests fail

#### Scenario: A command that does not exist

- **WHEN** the CLI skill names an `otr` command that `otr` does not have
- **THEN** the tests fail

#### Scenario: The guide offline

- **WHEN** a person who never signed in runs `otr skill`
- **THEN** the CLI skill is printed and no request is made

#### Scenario: The plugin

- **WHEN** a person installs the plugin in Claude Code and gives their address and token
- **THEN** Claude reaches their `/mcp` with that token, and the token is kept in the credential store

### Requirement: Many articles at once for agents and scripts

An agent over MCP and the CLI SHALL be able to make one change to many articles, named by their ids or as everything in a list (a
source, a folder, a collection, words, and what the list shows), to see first how many it would reach, and to take the last change
back. A change that names neither ids nor a list SHALL be refused.

#### Scenario: All of a source from the CLI

- **WHEN** a person runs `otr change skip -source ID`
- **THEN** every unread article of that source is skipped, the answer says how many, and names the command that takes it back

#### Scenario: Looking first

- **WHEN** an agent asks for a change of a folder with preview
- **THEN** the answer says how many articles it would reach, and nothing changes

#### Scenario: Nothing named

- **WHEN** an agent asks for a change without ids and without a list
- **THEN** the tool answers with an error, and nothing changes
