# accounts Specification

## Purpose
Who a server belongs to: the one person who sets it up, signing in and sessions, and a visitor of the demo.

## Requirements

### Requirement: The owner is made with the code in the log

While no account exists, the server SHALL print a setup code in its log and accept `POST /api/v1/setup` with that code
to make the account of the person the server belongs to. A server SHALL have one account: once it exists, setup SHALL
be refused, and no route SHALL make another.

#### Scenario: Wrong code

- **WHEN** someone sends setup with another code
- **THEN** the answer is 403 `wrong_code` and no account is made

#### Scenario: Second owner

- **WHEN** setup is sent again after the owner exists
- **THEN** the answer is 409 `set_up`

### Requirement: Signing in

The owner SHALL sign in with their email address, in any case, and password. Ten attempts a minute per address are
allowed on each route that takes a secret; more get 429 `slow_down`.

#### Scenario: Wrong password

- **WHEN** the password is wrong
- **THEN** the answer is 401 `wrong_sign_in`, the same as for an unknown address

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

### Requirement: The person changes who they are

The owner SHALL change their name, email address and picture in the settings. A new address SHALL need their password, at
most ten tries a minute, SHALL apply at once and SHALL end no sign-in. The picture SHALL be their initials or one of five
drawings, in one of twelve colours, or a photo; choosing another SHALL forget the photo. A photo SHALL keep nothing of its
file but the pixels chosen. Tokens and the demo's visitors SHALL change none of these.

#### Scenario: A new address

- **WHEN** the owner writes a new address and their password
- **THEN** the new address signs in and the old one does not, and every device signed in stays so

#### Scenario: An address written wrong

- **WHEN** the owner saved an address with a mistake and is signed out everywhere
- **THEN** `opentodoread reset-password` prints the address to sign in with, beside the new password

#### Scenario: A wrong password

- **WHEN** the password is wrong
- **THEN** the answer is 403 `wrong_password` and the address stays as it was

#### Scenario: A file that is not a photo

- **WHEN** what is sent as a photo is not a JPEG of 256 by 256 pixels
- **THEN** the answer is 400 `picture` and the picture stays as it was

#### Scenario: Signed out

- **WHEN** someone signed out asks for the photo or changes any of these
- **THEN** the answer is 401

### Requirement: The demo gives each visitor a sandbox

On a server with `OTR_DEMO=true`, a visitor SHALL get, with one button and without a password, a whole Read of their
own: a copy of the demo's, with its feeds and articles, apart from every other visitor's, deleted after a day and when
the server starts. Nobody SHALL sign in to the demo's own Read. At most 40 sandboxes SHALL live at once: a new visitor
SHALL take the place of the one unused for longest when it has not been used for 20 minutes, and SHALL otherwise be
asked to come back later.

#### Scenario: Two visitors

- **WHEN** two visitors try the demo and one keeps an article and changes a rule
- **THEN** the other sees neither

#### Scenario: Too many visitors

- **WHEN** 40 sandboxes are in use and someone tries the demo
- **THEN** the answer is 503 `demo_full`, and says to try again in a few minutes

#### Scenario: Abuse is closed

- **WHEN** a demo visitor tries to add a feed that is not in the demo's list or import OPML
- **THEN** the answer is 403 and nothing is fetched

### Requirement: A server with several people becomes the owner's

A server that an earlier version shared between several people SHALL, at its first start with this version, keep the
owner's account and everything of theirs: sources, articles read, saved and labelled, rules, watchers, memory, tokens,
sign-ins, and the links to their OpenTodo and mailbox. Without an owner, the oldest account SHALL be the one kept. The
other accounts SHALL be removed with everything of theirs, their keys included. Before that, when there is more than
one account, the server SHALL copy its database to `read-before-single-user.db` in its data folder, readable only by
its own user, and SHALL never read it again: it is the operator's to give out or delete.

#### Scenario: The owner notices nothing

- **WHEN** the owner of a server with two members updates it
- **THEN** they are still signed in, with the same sources, states, memory and tokens

#### Scenario: A member after the update

- **WHEN** a member signs in, or uses their token, after the update
- **THEN** the answer is 401, and what they had is in `read-before-single-user.db`

#### Scenario: A server of one person

- **WHEN** a server with one account updates
- **THEN** nothing of theirs changes and no copy is made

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

### Requirement: Reaching the makers before signing in

The page of who is not signed in SHALL end with a link named "Contact us" to the project's contact page, and SHALL show
the project's email address as text.

#### Scenario: Not signed in

- **WHEN** a person who is not signed in opens Read
- **THEN** under the form they see "Contact us" and the address, and the link opens the contact page outside the app
