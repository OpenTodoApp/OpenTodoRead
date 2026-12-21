## MODIFIED Requirements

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
