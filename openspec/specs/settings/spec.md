# settings Specification

## Purpose
Where the settings are and how they are laid out, as OpenTodo's.

## Requirements

### Requirement: The settings are a page

The settings SHALL be a page with an address per section, not a dialog. On a wide screen the app's sidebar SHALL stay
beside them, and the section list beside the open section, each scrolling on its own; on a narrow screen the list and
each section SHALL be pages of their own with a way back. The reader SHALL stay as it was under them.

#### Scenario: Opening a section

- **WHEN** a person chooses Rules in the settings
- **THEN** the address is `/settings/rules` and the rules are shown beside the list

#### Scenario: Reloading

- **WHEN** a person reloads `/settings/ai`
- **THEN** the server answers with the app, which opens the AI section

#### Scenario: Leaving by the sidebar

- **WHEN** a person in the settings on a computer chooses Explore in the sidebar
- **THEN** Explore is shown and Back leads to the settings again

### Requirement: The home of the settings

On a wide screen `/settings` SHALL show every section with one line on what it is for, and "Settings" at the top of a
section SHALL lead there.

#### Scenario: Back to the home

- **WHEN** a person reading Settings › AI chooses "Settings" at the top
- **THEN** the address is `/settings` and every section is listed with its line

### Requirement: What an action did

What an action in the settings did SHALL be said at the foot of the window for a few seconds, moving nothing on the page,
and SHALL go when another section opens.

#### Scenario: Changing section

- **WHEN** a person saves in Listening and opens About before the message goes
- **THEN** About shows no message

### Requirement: Moving in and out

Going deeper into the settings SHALL slide the page in and coming back SHALL slide it out, while the sidebar stays. It
SHALL be at once from the keyboard, for who asks for less motion, and where the browser cannot.

#### Scenario: Less motion

- **WHEN** a person whose device asks for less motion opens the settings
- **THEN** they are shown at once

### Requirement: About the project

Settings › About SHALL show the version the server runs and link to the documentation, the website, the source code,
the issues, the community, and the maintainer's Buy Me a Coffee and GitHub Sponsors pages. Inside the iPhone app it
SHALL NOT show the last two, which Apple may take for purchases outside its store. The app SHALL load nothing from
those addresses.

#### Scenario: Supporting the project

- **WHEN** a person opens Settings › About in a browser or in the Android app
- **THEN** the Buy Me a Coffee and GitHub Sponsors buttons are there, each opening its page in a new tab

#### Scenario: Inside the iPhone app

- **WHEN** a person opens Settings › About in the iPhone app
- **THEN** the two buttons are not there, and everything else is

### Requirement: Reporting a problem

About SHALL let a person write what went wrong and open it as a new GitHub issue or as an email to the project's
mailbox. The text SHALL end with the version, the browser, the language and whether the device is offline, which the
person can edit or delete. The app SHALL send nothing itself. A text too long for a link SHALL be copied instead, and
the dialog SHALL say so.

#### Scenario: By email

- **WHEN** a person writes "The list jumps" and chooses the email
- **THEN** their mail program opens a message to the mailbox with that subject and the text

#### Scenario: On GitHub

- **WHEN** they choose GitHub
- **THEN** the repository's bug form opens with the text and the version in their fields

### Requirement: Connecting something

Settings › Connected apps SHALL show first what is connected, when something is, then what else the person can connect:
Claude, Claude Code, another assistant, the command line, another RSS app or a script. Its address SHALL stay
`/settings/tokens`. Once one is connected, it SHALL show the steps to follow in order, and only the values that one
needs, each at its step with a button that copies it, and say that they are not shown again. For Claude the steps SHALL
say that the address must open from the internet, and SHALL NOT offer a way to sign in that the server does not have.
Removing one SHALL ask once more.

#### Scenario: Something is connected

- **WHEN** a person opens the page and Claude is connected
- **THEN** Claude is at the top, with when it was last used, and what else can be connected is below

#### Scenario: The command line

- **WHEN** a person chooses the command line and connects it
- **THEN** the page shows the `otr login` command with this server's address and the token, ready to copy

#### Scenario: Claude on the web

- **WHEN** a person chooses Claude and connects it
- **THEN** the page leads them to Claude's connectors, then gives the address of `/mcp`, then the token to send as
  `Authorization: Bearer`, and the whole header for a Claude that asks for it

#### Scenario: Claude Code

- **WHEN** a person chooses Claude Code and connects it
- **THEN** the page shows the command that adds Read in every folder, and the plugin as the other way

### Requirement: What each listening service gives

Settings › Listening SHALL say, for each service, what it gives, where it is then found and whether it is on, before any
field. Setting one up SHALL start from who does it: a provider Read knows fills its address and model, and a server of the
person's asks for them.

#### Scenario: A known provider

- **WHEN** a person sets up podcasts and chooses a provider in the list
- **THEN** its address is not asked, its model is proposed and the key is the one thing left to write

### Requirement: Analyses kept at once

In Settings › AI the switches for the analyses of new articles SHALL be kept as soon as they are touched, without the rest of
the form, and SHALL not work before a model is chosen.

#### Scenario: A switch while the model is being changed

- **WHEN** a person has written another model without saving, and turns on an analysis
- **THEN** the analysis is on with the saved model, and the other model is still there to save

### Requirement: Contact us

Settings › About SHALL have a "Contact us" entry, first in its help, which shows the project's email address and opens
the project's contact page.

#### Scenario: Finding the address

- **WHEN** a person opens Settings › About
- **THEN** "Contact us" is there with the address, readable without opening anything

### Requirement: Interface language

The app SHALL speak English, Italian, Ukrainian and Russian. By default it SHALL use the first supported language of
the device, falling back to English. The person SHALL be able to override that choice in Settings › Account, or return
to the device language. The preference SHALL be stored on that device only. The document language and date/number
formatting SHALL follow the chosen language.

#### Scenario: Ukrainian device

- **WHEN** a person opens Read on a device whose first supported language is Ukrainian
- **THEN** labels, controls and messages are in Ukrainian and the document language is `uk`

#### Scenario: Russian device

- **WHEN** a person opens Read on a device whose first supported language is Russian
- **THEN** labels, controls and messages are in Russian, the reasons of the five and the AI's answers too, and the
  document language is `ru`

#### Scenario: Override

- **WHEN** the person chooses English on a Ukrainian device
- **THEN** the app speaks English after reload, while another device is unaffected

#### Scenario: Intervals

- **WHEN** the interface is Ukrainian and an update interval is 65 minutes
- **THEN** it is described as 65 minutes rather than a fractional number of hours

### Requirement: The search engine for new sites

Settings › Search SHALL let the person choose the engine that finds new sites and what a watcher looks for on the web (see `watchers`): Tavily, Brave or Exa with their own key, or their own
SearXNG with its address. It SHALL say what each asks for and link to where its key is given. One press SHALL make a search with it and
keep it only when it answers; otherwise the page SHALL say why. The key SHALL be kept only on the server, apart from the database, and SHALL
never be shown again. No key SHALL come with Read. A search without an engine SHALL ask for one there and then, and go on by
itself once it is connected. Only a person signed in SHALL change it, not a token.

#### Scenario: The first search

- **WHEN** a person without an engine searches a subject, pastes a key and connects
- **THEN** the key is tried and kept, and the search they had asked for starts

#### Scenario: A wrong key

- **WHEN** the engine refuses the key
- **THEN** the page says so, and nothing is kept

#### Scenario: SearXNG without JSON

- **WHEN** the person's SearXNG does not answer in JSON
- **THEN** the page says what to change in its settings

#### Scenario: Disconnecting

- **WHEN** the person disconnects the engine
- **THEN** its key is deleted, and nothing is searched until they connect one, by a watcher either

#### Scenario: Signed out

- **WHEN** a request without a sign-in, or with a token, changes the engine
- **THEN** it is refused
