## ADDED Requirements

### Requirement: Zoom only when it is wanted

On a touch screen every field a person types or chooses in SHALL have text of at least 16 px, so that no browser zooms the page
into it, and a double tap SHALL NOT zoom the page. A device SHALL have a switch, in the settings' Appearance, for zooming the page
with two fingers. Until the person chooses, it SHALL be off in the phone apps and when Read is installed on the home screen, and on
in a browser. The text size of articles and the device's own zoom SHALL NOT depend on it.

#### Scenario: A field on an iPhone

- **WHEN** a person presses the search field on an iPhone
- **THEN** the page stays at its size, and is at its size when the keyboard closes

#### Scenario: Two fingers by accident

- **WHEN** two fingers move apart on a page of the app
- **THEN** the page does not grow

#### Scenario: Someone who needs it

- **WHEN** a person turns on "Zoom with two fingers"
- **THEN** two fingers enlarge the page on that device, now and the next time
