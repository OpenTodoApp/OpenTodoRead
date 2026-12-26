## MODIFIED Requirements

### Requirement: Connecting something

Settings › Connected apps SHALL show first what is connected, when something is, then what else the person can connect:
Claude, Claude Code, another assistant, the command line, another RSS app or a script. Its address SHALL stay
`/settings/tokens`. Once one is connected, it SHALL show the steps to follow in order, and only the values that one
needs, each at its step with a button that copies it, and say that they are not shown again. For Claude the steps SHALL
say that the address must open from the internet, and SHALL NOT offer a way to sign in that the server does not have.
Removing one SHALL ask once more.

#### Scenario: Something is connected

- **WHEN** a person opens the page and Claude is connected
- **THEN** Claude is at the top, with when it was last used, and what else can be connected is below

#### Scenario: The command line

- **WHEN** a person chooses the command line and connects it
- **THEN** the page shows the `otr login` command with this server's address and the token, ready to copy

#### Scenario: Claude on the web

- **WHEN** a person chooses Claude and connects it
- **THEN** the page leads them to Claude's connectors, then gives the address of `/mcp`, then the token to send as
  `Authorization: Bearer`, and the whole header for a Claude that asks for it

#### Scenario: Claude Code

- **WHEN** a person chooses Claude Code and connects it
- **THEN** the page shows the command that adds Read in every folder, and the plugin as the other way
