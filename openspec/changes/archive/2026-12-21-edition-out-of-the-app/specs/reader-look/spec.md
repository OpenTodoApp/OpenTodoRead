## MODIFIED Requirements

### Requirement: Pills

On a narrow screen a row of pills above the list SHALL switch between unread, later, all and saved, and list what is
talked about when the AI reads articles for it. On a wide screen the sidebar holds the same places.

#### Scenario: What is talked about

- **WHEN** a person chooses the pill of an organisation
- **THEN** the list shows the articles about it

## REMOVED Requirements

### Requirement: The edition page

**Reason**: The maintainer no longer wants the edition in the app, for now.

**Migration**: The edition stays in the API, MCP (`get_edition`) and `otr edition`.
