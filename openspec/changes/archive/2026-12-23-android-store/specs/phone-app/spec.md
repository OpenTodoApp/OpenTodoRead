## ADDED Requirements

### Requirement: The page tells the app today's five
The web app SHALL send the app, through bridge version 1, today's five with whether each is read whenever either
changes, and a `signed-out` message when the person signs out. The app SHALL accept messages only from the saved
server's main frame and SHALL ignore any it does not know.

#### Scenario: Reading one of the five
- **WHEN** the person reads one of today's five in the app
- **THEN** the app is told the five again with that one read

#### Scenario: Another page
- **WHEN** an embedded page of another origin posts a message
- **THEN** the app does not receive it

### Requirement: A widget with the five
The Android app SHALL offer a home-screen widget showing today's five as the page last told them and how many are
left; a row SHALL open its article in the app. Signing out or changing server SHALL empty it.

#### Scenario: Opening from the widget
- **WHEN** the person taps a title in the widget
- **THEN** the app opens `/?item=ID` on the saved server

### Requirement: The demo from the first screen
The first screen SHALL offer the public demo, which needs no account.

#### Scenario: Trying the demo
- **WHEN** the person taps "Try the demo"
- **THEN** the app checks and opens demo-read.open-todo.app

### Requirement: Signed releases
A release tag SHALL produce the Android APK and AAB signed with the release key from the `signing` environment, attach
them to the release, and upload the AAB to Google Play's internal track when the service account is set. Without the
secrets the release SHALL still succeed, with a warning. Nothing SHALL be promoted to production by CI.

#### Scenario: No key yet
- **WHEN** a tag is pushed and the signing environment has no keystore
- **THEN** the release has no Android files and says so in a warning
