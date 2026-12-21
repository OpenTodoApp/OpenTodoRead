# phone-app Specification

## Purpose
Read on a phone as an app: a thin Android shell around the person's own Read server, with the web app as the engine.

## Requirements

### Requirement: An Android app for a person's own server
The Android app SHALL ask once for the address of the person's Read server, SHALL accept it only when
`/api/v1/status` answers as Read, and SHALL then show that server's web app. It SHALL hold no reading logic of its own
and SHALL use no third-party library.

#### Scenario: First start
- **WHEN** the app starts with no server saved
- **THEN** it asks for an address, checks `/api/v1/status`, saves the origin and opens the web app

#### Scenario: Server unreachable
- **WHEN** the saved server does not answer
- **THEN** the app shows a native page with "Try again" and "Change server"

### Requirement: Only the server opens inside the app
The app SHALL load inside its WebView only addresses on the saved server's origin; any other link SHALL open in the
person's browser.

#### Scenario: A link to another site
- **WHEN** the person taps a link to another site in an article
- **THEN** it opens in the browser and the app stays on Read

### Requirement: Sharing to Read and going back
Text or a link shared to the app SHALL open the web app's `/share` sheet with it. The system Back SHALL first close an
open article, then leave the app.

#### Scenario: Sharing a link
- **WHEN** another app shares `https://example.com/post` to Read
- **THEN** Read opens `/share?url=…` and offers to follow the site, to ask what the person knows, or to search

#### Scenario: Back from an article
- **WHEN** an article is open and the person goes back
- **THEN** the article closes and the list is shown
