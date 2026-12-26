## MODIFIED Requirements

### Requirement: Passwords for other RSS apps

The owner SHALL make a named password for each RSS app in Settings › Connected apps and remove it; it SHALL be shown only when it
is made, with the address and the user name to copy. It SHALL open the Google Reader API and nothing else, and neither
the account's password, nor a session, nor a token SHALL open that API. Capitals, spaces and dashes SHALL NOT matter when
it is typed, nor SHALL the user name. Signing in SHALL allow 10 attempts a minute per address. On the public demo no
password SHALL be made and the API SHALL be closed.

#### Scenario: Signing in

- **WHEN** an app signs in with the address and the password Read showed
- **THEN** it can ask for the sources and articles, and Settings › Connected apps says when the password was last used

#### Scenario: Something else in place of the password

- **WHEN** an app signs in with the account's password, or a token, or nothing
- **THEN** the answer is 401 and says where to make a password

#### Scenario: An app's password somewhere else

- **WHEN** a request to `/api/v1` or `/mcp` carries an app's password
- **THEN** the answer is 401

#### Scenario: Removed

- **WHEN** the owner removes the password
- **THEN** the app's next request is answered with 401
