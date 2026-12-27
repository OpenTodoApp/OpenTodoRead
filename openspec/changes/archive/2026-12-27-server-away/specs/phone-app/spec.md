## MODIFIED Requirements

### Requirement: An Android app for a person's own server
The Android app SHALL ask once for the address of the person's Read server, SHALL accept it only when
`/api/v1/status` answers as Read, and SHALL then show that server's web app. It SHALL hold no reading logic of its own
and SHALL use no third-party library.

#### Scenario: First start
- **WHEN** the app starts with no server saved
- **THEN** it asks for an address, checks `/api/v1/status`, saves the origin and opens the web app

#### Scenario: Server unreachable
- **WHEN** the saved server does not answer and the web app has no copy on the device
- **THEN** the app shows a native page with "Try again" and "Change server"

#### Scenario: Server unreachable, with a copy
- **WHEN** the saved server does not answer and the web app has its copy on the device
- **THEN** the web app opens from the copy and says that the server does not answer

### Requirement: A widget with the five
The Android app SHALL offer a home-screen widget showing today's five as the page last told them and how many are
left; a row SHALL open its article in the app. Signing out or changing server SHALL empty it.
Every row shown SHALL be whole: where the height is short the widget SHALL leave out the sources before any title, and
where the titles do not fit either it SHALL leave out the articles already read first.

#### Scenario: Four by three
- **WHEN** the widget is four cells by three and the five have long titles
- **THEN** the five titles are shown whole or cut with an ellipsis after two lines, without their sources

#### Scenario: Made taller
- **WHEN** the person makes the widget tall enough
- **THEN** each title has its source and minutes under it

#### Scenario: Opening from the widget
- **WHEN** the person taps a title in the widget
- **THEN** the app opens `/?item=ID` on the saved server
