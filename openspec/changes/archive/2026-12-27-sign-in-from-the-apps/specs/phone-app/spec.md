## ADDED Requirements

### Requirement: Signing in with a provider from the apps

The Android and iPhone apps SHALL sign in with the owner's provider in the system's browser, never in their web view. An app
SHALL take up the server's start address itself, with a challenge and a state of its own. Back from the provider the
server SHALL ask the person, on a page in that browser that names the server and the account, whether to sign in on this
device, and SHALL sign in only the app: with a code that counts once, within two minutes, and only with the verifier that
app holds. The browser SHALL not be signed in to Read. An app that cannot do this SHALL be shown to update, or to use the
browser. Connecting a provider SHALL stay in the browser.

#### Scenario: Signing in from the app

- **WHEN** the owner chooses the provider in the app, signs in in the browser and confirms
- **THEN** the app comes back and is signed in, and the browser is not

#### Scenario: Cancelling

- **WHEN** the person cancels on that page, or closes the browser
- **THEN** nobody is signed in and the app stays on its sign-in page

#### Scenario: Another app takes the code

- **WHEN** another app opens the address the code is sent to, or tries the code
- **THEN** it has no session, and the code no longer works

#### Scenario: It does not work

- **WHEN** the provider refuses, or somebody else signs in
- **THEN** the app's sign-in page says so, as in the browser
