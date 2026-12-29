## ADDED Requirements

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
