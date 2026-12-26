## MODIFIED Requirements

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
