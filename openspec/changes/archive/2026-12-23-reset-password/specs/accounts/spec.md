## ADDED Requirements

### Requirement: A forgotten password

`opentodoread reset-password`, run where the server's data is, SHALL give the owner a new password made at random, print
it once, and end every sign-in, while the server runs or not. It SHALL change nothing else: tokens and app passwords stay.
It SHALL take no password, and SHALL refuse on the demo and while no account exists. No route SHALL do the same.

#### Scenario: The owner forgot it

- **WHEN** they run `opentodoread reset-password` on their server
- **THEN** the password it prints signs them in, the old one does not, and what they read and kept is as before

#### Scenario: Nobody has an account yet

- **WHEN** the command runs on a server that was never set up
- **THEN** it fails, and says to open the server's address to make the account
