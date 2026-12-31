## MODIFIED Requirements

### Requirement: The row of the person's apps

When Read is linked to OpenTodo, the sidebar and the phone's drawer SHALL show the person's other apps of the family above
the account, as icons in one row; the strip of icons SHALL stack them above the settings. OpenTodo SHALL come first, then
OpenTodo Family, then OpenTodo Read at another address, then OpenTodo Wall. Each SHALL be an ordinary link named after its app, with the host
added when the same app is there twice, and SHALL show its name as a tip. An app this version does not know SHALL be left
out. With no other app there SHALL be no row.

#### Scenario: To OpenTodo and back

- **WHEN** a person whose Read is linked chooses OpenTodo's icon at the foot of the sidebar
- **THEN** their OpenTodo opens in the same tab

#### Scenario: Read on its own

- **WHEN** Read is not linked to OpenTodo
- **THEN** the sidebar ends with the account, without a row
