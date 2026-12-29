## ADDED Requirements

### Requirement: The apps notify
The phone apps SHALL notify the person of what their watchers and sources notify, once the person allows it in the app and
in the phone's own question. The app SHALL ask only the person's own server, in the background, with the widget's key: about
every 15 minutes on Android and when iOS lets it on an iPhone. No other server SHALL take part. The page SHALL say that a
notification can come late. Touching one SHALL open its article, its watcher or its source in the app. Signing out,
changing server or removing the device from another one SHALL end them. An app too old for this SHALL be shown to update.

#### Scenario: Allowing it
- **WHEN** the person turns on "Allow notifications" in the app and says yes to the phone
- **THEN** the app is among the devices, and asks the server from then on

#### Scenario: The phone says no
- **WHEN** the person says no to the phone's question
- **THEN** the switch stays off, the page says where to allow it, and the server keeps no device

#### Scenario: A new article
- **WHEN** a source that notifies brings an article and the app asks
- **THEN** the phone shows one notification with the source and the title, and the next time it asks shows nothing

#### Scenario: Read meanwhile
- **WHEN** the article was read on a computer before the app asks
- **THEN** the phone shows nothing

#### Scenario: Not allowed
- **WHEN** the widget's key asks for the news on a phone whose app is not among the devices
- **THEN** the server answers that notifications are off, with no title

#### Scenario: Removed elsewhere
- **WHEN** the person removes the phone from the devices on a computer
- **THEN** the app stops asking at its next question
