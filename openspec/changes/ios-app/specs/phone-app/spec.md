## ADDED Requirements

### Requirement: An iPhone app with the same rules
The iOS app SHALL ask for the server or offer the demo as the Android app does, SHALL load only the saved origin in its
web view (other addresses open in Safari), SHALL accept bridge messages only from that origin's main frame, and SHALL
use no third-party code.

#### Scenario: A link to another site
- **WHEN** the person taps a link to another site in an article
- **THEN** Safari opens it and the app stays on Read

### Requirement: Sharing and the widget on iPhone
The share extension SHALL open the web app's share sheet with the shared page. The widget "Your five" SHALL show the
five the page last told the app, in small, medium and large sizes, and a title SHALL open its article in the app.

#### Scenario: Sharing from Safari
- **WHEN** the person shares a page from Safari to Read
- **THEN** Read opens `/share` with that page

### Requirement: TestFlight, never review, from a release
Every release tag SHALL upload the iPhone app to TestFlight when the App Store Connect key is set, and SHALL NOT submit
it for App Store review; without the key the release SHALL succeed with a warning.

#### Scenario: A release
- **WHEN** a tag is released and the release environment holds the key
- **THEN** a build is processed in TestFlight and nothing is submitted for review
