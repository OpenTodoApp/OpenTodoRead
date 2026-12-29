## ADDED Requirements

### Requirement: The widget asks by itself
The apps SHALL get, with the page's sign-in, a key for the widget that opens today's five (title, source, minutes, read or
not) and nothing else. The key SHALL be kept only on the phone, out of backups, and SHALL end when the person signs out,
when their sign-in ends, and when the app is given another server. With it the widget SHALL ask the server about every hour,
never before 5 in the morning on the phone's clock, and SHALL keep the five it has when there is no answer. Five that did
not come today SHALL be shown with their day.

#### Scenario: In the morning
- **WHEN** the app was not opened since yesterday and the widget asks after 5
- **THEN** the server chooses the five of the day if nobody asked before, and the widget shows them

#### Scenario: Read elsewhere
- **WHEN** an article of the five was read on a computer
- **THEN** the widget shows it in a quieter colour the next time it asks

#### Scenario: No answer
- **WHEN** the server does not answer and the five came yesterday
- **THEN** the widget keeps them and shows yesterday's date

#### Scenario: The key elsewhere
- **WHEN** the widget's key is sent to any other route, or a token to the widget's
- **THEN** the server answers 401

#### Scenario: Signed out
- **WHEN** the person signs that phone out, from any device
- **THEN** its widget's key opens nothing

## MODIFIED Requirements

### Requirement: A widget with the five
The Android app SHALL offer a home-screen widget showing today's five, as the page or the server last told them, and how many are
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

### Requirement: Sharing and the widget on iPhone
The share extension SHALL open the web app's share sheet with the shared page. The widget "Your five" SHALL show the
five the page or the server last told the app, in small, medium and large sizes, and a title SHALL open its article in the app.

#### Scenario: Sharing from Safari
- **WHEN** the person shares a page from Safari to Read
- **THEN** Read opens `/share` with that page
