## ADDED Requirements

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
