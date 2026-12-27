# help Specification

## Purpose
The help beside each title, and the guide it opens: the same pages in the app, the repository and the website.

## Requirements

### Requirement: Help beside a title

Each main screen, each settings section with something to learn, and the dialogs for a watcher and for a source SHALL
have one question mark right after the title and its count, named after it for assistive technology. It SHALL open the page of the
guide about that screen in a panel over it, the whole screen on a phone, leaving what the person was doing as it was.
Escape, the close button and a click outside SHALL close it.

#### Scenario: From a screen

- **WHEN** a person chooses the question mark beside "Library"
- **THEN** the page of the guide about the library opens over the screen, and closing it shows the screen as it was

#### Scenario: From a half-filled form

- **WHEN** a person has typed an address in "Add a source", opens the help and closes it
- **THEN** the address is still there

#### Scenario: No network

- **WHEN** the guide was never opened on the device and the server cannot be reached
- **THEN** the panel says so, and the screen keeps working

### Requirement: The guide

The guide SHALL have a page for each main feature, in every language of the app, saying what it is for with an example
or a comparison, how to use it in the words the app shows, and how to do the same from the CLI, the API and MCP where
that is possible. Links between pages SHALL stay in the panel. The panel SHALL list all the pages and SHALL lead to the
same page on the website. The guide SHALL come with the app, of its version, and opening it SHALL ask nothing of any
other address.

#### Scenario: From one page to another

- **WHEN** a person reading about the library chooses "memory"
- **THEN** the page about the memory is in the panel, and one action leads to the list of pages

#### Scenario: In the person's language

- **WHEN** the app is in Italian
- **THEN** the guide is in Italian
