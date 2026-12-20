# accounts Specification

## Purpose
Who can use a server: the owner who sets it up, the members they invite, sign in and sessions.

## Requirements

### Requirement: The owner is made with the code in the log

While no account exists, the server SHALL print a setup code in its log and accept `POST /api/v1/setup` with that
code to make the owner's account. Once an owner exists, setup SHALL be refused.

#### Scenario: Wrong code

- **WHEN** someone sends setup with another code
- **THEN** the answer is 403 `wrong_code` and no account is made

#### Scenario: Second owner

- **WHEN** setup is sent again after the owner exists
- **THEN** the answer is 409 `set_up`

### Requirement: People join with an invite link

The owner SHALL make invite links that work once, for seven days. The secret SHALL be after `#` in the link.

#### Scenario: A used link

- **WHEN** a link that was used is opened
- **THEN** the page says it has been used or has expired, and asks for a new one

#### Scenario: Signed out

- **WHEN** someone without a sign-in asks to make an invite
- **THEN** the answer is 401 `signed_out`

### Requirement: Signing in

People SHALL sign in with their email address, in any case, and password. Ten attempts a minute per address are
allowed on each route that takes a secret; more get 429 `slow_down`.

#### Scenario: Wrong password

- **WHEN** the password is wrong
- **THEN** the answer is 401 `wrong_sign_in`, the same as for an unknown address

### Requirement: The demo gives each visitor a sandbox

On a server with `OTR_DEMO=true`, a visitor SHALL get, with one button, an account of their own without a password
that follows the demo's feeds and is deleted after a day.

#### Scenario: Abuse is closed

- **WHEN** a demo visitor tries to add a feed that is not in the demo's list, import OPML or invite someone
- **THEN** the answer is 403 and nothing is fetched
