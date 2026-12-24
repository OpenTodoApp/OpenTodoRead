## MODIFIED Requirements

### Requirement: TestFlight and App Store review from a release
Every final release tag whose iPhone app is not the one of the release before SHALL upload it to TestFlight when the App
Store Connect key is set and SHALL then submit it for App Store review, released after Apple's approval; a release
candidate SHALL only be uploaded. A tag that leaves the app as it was SHALL send nothing to Apple and SHALL say so.
Without the key the release SHALL succeed with a warning.

#### Scenario: A release
- **WHEN** a final tag that changes the iPhone app is released and the release environment holds the key
- **THEN** a build is processed in TestFlight and submitted for App Store review

#### Scenario: A release that leaves the app as it was
- **WHEN** a final tag is released and `mobile/ios` is as in the release before, but for its store texts
- **THEN** nothing is uploaded, and a version waiting for Apple's review keeps its place

#### Scenario: A release candidate
- **WHEN** a tag with `-rc.` is released
- **THEN** the build is only uploaded to TestFlight
