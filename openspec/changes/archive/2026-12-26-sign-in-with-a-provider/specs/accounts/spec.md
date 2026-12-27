## ADDED Requirements

### Requirement: Signing in with a provider

With `OTR_OIDC_ISSUER` and `OTR_OIDC_CLIENT_ID`, the owner SHALL be able to sign in with that OpenID Connect provider,
through the authorization-code flow with PKCE. Only the identity the owner connected, by its issuer and subject, SHALL sign
in: neither the first to come nor one with the owner's email address. Connecting and disconnecting SHALL need a session and
the owner's password, at most ten tries a minute, and SHALL be refused to tokens. Disconnecting SHALL end every other
sign-in, and an identity SHALL be connected only while none is. A sign-in SHALL count once, within ten minutes, and only in the browser that started it; one that connects, only in
the session that asked. The server SHALL not start with a provider that is not https, or without `OTR_PUBLIC_URL`. It
SHALL ask the provider nothing until someone signs in with it or connects it. The demo SHALL have no provider.

#### Scenario: The owner connects and signs in

- **WHEN** the owner connects their identity in the settings and later chooses the provider on the sign-in page
- **THEN** they are signed in, and the password still signs in too

#### Scenario: Somebody else of the same provider

- **WHEN** another identity of the provider signs in, with the owner's email address
- **THEN** nobody is signed in, and the sign-in page says that it is not the account connected to the server

#### Scenario: Nothing is connected

- **WHEN** a provider is set and no identity is connected
- **THEN** the sign-in page does not offer it, and nobody signs in with it

#### Scenario: The provider does not answer

- **WHEN** the provider cannot be reached or answers something that cannot be verified
- **THEN** the page says that signing in did not work, and the server's log says why

### Requirement: Signing in with the provider alone

With `OTR_OIDC_SSO_ONLY=true` the password SHALL sign nobody in while an identity of the provider is connected, and SHALL
sign in while none is. Tokens and the passwords of other RSS apps SHALL work as before.

#### Scenario: The password

- **WHEN** the owner's address and password are sent while an identity is connected
- **THEN** the answer is 403 `sso_only`

#### Scenario: Set before connecting

- **WHEN** the variable is set and no identity is connected, or the one connected is of another issuer
- **THEN** the password signs in

#### Scenario: The provider is lost

- **WHEN** the owner runs `opentodoread reset-password`
- **THEN** the identity is disconnected and the new password signs in

## MODIFIED Requirements

### Requirement: A forgotten password

`opentodoread reset-password`, run where the server's data is, SHALL give the owner a new password made at random, print
it once with the address to sign in with, disconnect the identity of their provider and end every sign-in, while the server
runs or not. It SHALL change nothing else: tokens and app passwords stay.
With `OTR_NEW_PASSWORD` it SHALL set that password instead and SHALL NOT print it; one that is too short SHALL be refused
and change nothing. The variable alone SHALL do nothing. The command SHALL take no password as an argument, and SHALL refuse
on the demo and while no account exists. No route SHALL do the same.

#### Scenario: The owner forgot it

- **WHEN** they run `opentodoread reset-password` on their server
- **THEN** the password it prints signs them in, the old one does not, and what they read and kept is as before

#### Scenario: Nobody has an account yet

- **WHEN** the command runs on a server that was never set up
- **THEN** it fails, and says to open the server's address to make the account

#### Scenario: The host hides what the command prints

- **WHEN** the command runs with a password of 10 characters or more in `OTR_NEW_PASSWORD`
- **THEN** that password signs the owner in, and is not in what the command prints
