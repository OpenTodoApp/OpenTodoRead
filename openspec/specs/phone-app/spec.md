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
- **WHEN** the saved server does not answer and the web app has no copy on the device
- **THEN** the app shows a native page with "Try again" and "Change server"

#### Scenario: Server unreachable, with a copy
- **WHEN** the saved server does not answer and the web app has its copy on the device
- **THEN** the web app opens from the copy and says that the server does not answer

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
- **THEN** Read opens `/share?url=…` and offers to keep the page, to follow the site, to ask what the person knows, or to search

#### Scenario: Back from an article
- **WHEN** an article is open and the person goes back
- **THEN** the article closes and the list is shown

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

### Requirement: An iPhone app with the same rules
The iOS app SHALL ask for the server or offer the demo as the Android app does, SHALL load only the saved origin in its
web view (other addresses open in Safari), SHALL accept bridge messages only from that origin's main frame, and SHALL
use no third-party code.

#### Scenario: A link to another site
- **WHEN** the person taps a link to another site in an article
- **THEN** Safari opens it and the app stays on Read

### Requirement: Sharing and the widget on iPhone
The share extension SHALL open the web app's share sheet with the shared page. The widget "Your five" SHALL show the
five the page or the server last told the app, in small, medium and large sizes, and a title SHALL open its article in the app.

#### Scenario: Sharing from Safari
- **WHEN** the person shares a page from Safari to Read
- **THEN** Read opens `/share` with that page

### Requirement: TestFlight and App Store review from a release
Every final release tag whose iPhone app is not the one of the release before SHALL upload it to TestFlight when the App
Store Connect key is set and SHALL then submit it for App Store review, released after Apple's approval; a release
candidate SHALL only be uploaded. A tag that leaves the app as it was SHALL send nothing to Apple and SHALL say so.
A tag the repository names as held from Apple SHALL send nothing either, and the release after it SHALL be compared with
the last one that was not held.
Without the key the release SHALL succeed with a warning.

#### Scenario: A release
- **WHEN** a final tag that changes the iPhone app is released and the release environment holds the key
- **THEN** a build is processed in TestFlight and submitted for App Store review

#### Scenario: A release that leaves the app as it was
- **WHEN** a final tag is released and `mobile/ios` is as in the release before, but for its store texts
- **THEN** nothing is uploaded, and a version waiting for Apple's review keeps its place

#### Scenario: A release held from Apple
- **WHEN** a final tag named in `scripts/release/held-from-apple` changes the iPhone app and is released
- **THEN** nothing is uploaded, a version Apple is reviewing keeps its place, and the next release not held sends the app

#### Scenario: A release candidate
- **WHEN** a tag with `-rc.` is released
- **THEN** the build is only uploaded to TestFlight

### Requirement: The iPhone app opens without a network

The iPhone app SHALL keep a copy of the last page of the person's server that it showed, written when the app leaves
the screen and at most once a minute when the page tells it today's five, in the app's own caches with complete file
protection. When the server does not answer, the app SHALL show that copy with its scripts off, and a note at the
bottom that says it is what Read last showed, with "Try again". The copy SHALL be removed when the person signs out and
when they change server.

#### Scenario: On a train

- **WHEN** a person opens the iPhone app without a network, after reading in it before
- **THEN** the page they last saw is shown as it was, with the note and "Try again" at the bottom, and no request is
  made by its scripts

#### Scenario: Never seen

- **WHEN** the server does not answer and the app has no copy
- **THEN** the app says the server can't be reached, with "Try again" and "Change server"

#### Scenario: Signing out

- **WHEN** the person signs out or changes server
- **THEN** the copy is removed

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

### Requirement: The system bars follow the theme

Inside the phone apps the page SHALL tell the app the colour of its canvas (`{ v: 1, kind: "bars", color: "#rrggbb" }`)
when it starts and whenever the theme or the phone's appearance changes it, and only when the colour is new. The app
SHALL paint the room of the system bars in that colour, with dark icons when the colour's relative luminance is above
0.179 and light icons otherwise, and SHALL keep the colour so the next launch starts in it. A malformed colour SHALL
change nothing. In a browser nothing is sent.

#### Scenario: A light theme on a dark phone

- **WHEN** the phone is dark and Read's appearance is set to Light
- **THEN** the status bar's room is Read's light canvas and its icons are dark

#### Scenario: A theme of its own

- **WHEN** the person chooses Gruvbox Dark
- **THEN** the room takes Gruvbox's canvas and the icons turn light, without reopening the app

#### Scenario: The next launch

- **WHEN** the app opens again
- **THEN** the room has the last colour the page told before the page draws

### Requirement: A server that asks for a certificate
When the person's server, or a proxy in front of it, asks for a certificate of the phone (mutual TLS), both apps SHALL
say so and SHALL let the person choose one: on Android among those installed on the phone, in Android's own picker; on
iPhone from a `.p12` file with its password. The app SHALL offer the certificate only to the server it was chosen for,
for every request it makes to it. The Android app SHALL keep only the certificate's name; the iPhone app SHALL keep the
certificate and its key in its keychain on that device only, and SHALL NOT keep the file or its password. Changing server
SHALL forget it. A server that asks but answers without one SHALL open as any other.

#### Scenario: First start
- **WHEN** the person connects to a server that refuses a phone without a certificate
- **THEN** the app says that the server asks for one and shows "Choose certificate", and once a good one is chosen it
  connects

#### Scenario: A certificate that is not accepted
- **WHEN** the server refuses the certificate chosen, on the first screen or later because it has expired
- **THEN** the app says that it was not accepted and offers to choose another

#### Scenario: A wrong password
- **WHEN** the person types a wrong password for the `.p12` file on an iPhone
- **THEN** the app says so and asks again, and keeps nothing

#### Scenario: Another server
- **WHEN** a server other than the one it was chosen for asks for a certificate
- **THEN** it is not offered

#### Scenario: Changing server
- **WHEN** the person chooses "Change server"
- **THEN** the certificate is forgotten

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

### Requirement: Contacts from the first screen

The Android app's first screen SHALL offer "Contact us", which opens the project's contact page in the browser, before
any server is chosen.

#### Scenario: Before choosing a server

- **WHEN** a person who has not connected a server taps "Contact us"
- **THEN** the project's contact page opens in their browser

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

### Requirement: Another server
In the phone apps the demo SHALL offer the person's own server, on its first page and in the line at the top, and the pages for signing in
SHALL offer to change server. Choosing it SHALL bring back the app's first page, which asks for an address, and SHALL forget
what the app held of the server before. In a browser, and in an app too old for it, neither SHALL be shown.

#### Scenario: After the demo
- **WHEN** a person who tried the demo in the app chooses "Use your own server"
- **THEN** the app asks for the address of a server, and opens it from then on

#### Scenario: A wrong server
- **WHEN** a person on the page for signing in of another server chooses "Change server"
- **THEN** the app asks for the address again
