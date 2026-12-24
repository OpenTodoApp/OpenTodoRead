## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: A forgotten password

`opentodoread reset-password`, run where the server's data is, SHALL give the owner a new password made at random, print
it once with the address to sign in with, and end every sign-in, while the server runs or not. It SHALL change nothing
else: tokens and app passwords stay.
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
