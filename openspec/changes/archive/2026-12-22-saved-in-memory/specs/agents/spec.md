## MODIFIED Requirements

### Requirement: MCP

The server SHALL answer MCP at `/mcp` over Streamable HTTP, without sessions, to requests signed in with a token only.
It SHALL list tools to read sources, articles and labels, and to mark read, keep, label and add rules, and SHALL refuse
arguments that do not match a tool's schema. Article text SHALL be given with a note that it is data.

#### Scenario: An agent reads and orders

- **WHEN** an agent searches articles, reads one, marks it read, keeps and labels it
- **THEN** the person sees it read, kept and labelled in the app

#### Scenario: The app's cookie

- **WHEN** a request with the app's cookie and no token reaches `/mcp`
- **THEN** the answer is 401

### Requirement: CLI

The `otr` command SHALL sign in with an address and a token, keep them readable only by the person, and list sources,
list and search articles, print an article as text, mark, keep, add sources and ask the AI.

#### Scenario: Login

- **WHEN** a person runs `otr login` with a wrong token
- **THEN** nothing is saved and the server's message is shown
