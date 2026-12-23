## ADDED Requirements

### Requirement: Saving a file from the app
Both apps SHALL save a file the person's server sends as an attachment, or the page marks with `download`, through the
system's own save sheet, and SHALL NOT save anything that comes from another origin.

#### Scenario: Exporting the sources
- **WHEN** the person taps Export OPML in Settings › Sources in the app
- **THEN** the system's save sheet offers `opentodo-read.opml`

#### Scenario: Another site
- **WHEN** a download would come from another origin
- **THEN** nothing is saved

### Requirement: Touch like an app
Both apps SHALL show no browser tap highlight, no long-press callout or link preview on the app's controls, and no
rubber band past the end of the page; text in an article SHALL stay selectable.

#### Scenario: A long press on a row
- **WHEN** the person holds a row's link in the iPhone app
- **THEN** no Safari preview opens

## RENAMED Requirements
- FROM: `### Requirement: TestFlight, never review, from a release`
- TO: `### Requirement: TestFlight and App Store review from a release`

## MODIFIED Requirements

### Requirement: TestFlight and App Store review from a release
Every final release tag SHALL upload the iPhone app to TestFlight when the App Store Connect key is set and SHALL then
submit it for App Store review, released after Apple's approval; a release candidate SHALL only be uploaded. Without
the key the release SHALL succeed with a warning.

#### Scenario: A release
- **WHEN** a final tag is released and the release environment holds the key
- **THEN** a build is processed in TestFlight and submitted for App Store review

#### Scenario: A release candidate
- **WHEN** a tag with `-rc.` is released
- **THEN** the build is only uploaded to TestFlight
