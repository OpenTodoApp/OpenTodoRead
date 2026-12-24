# themes Specification

## Purpose
How the app looks: light or dark, in OpenTodo's look or in a theme, with the very same theme documents as OpenTodo.

## Requirements

### Requirement: Choosing a theme

A person SHALL choose the mode (the device's, light or dark), one theme for light and one for dark. The themes offered
SHALL be OpenTodo's: its light and dark look, which are the defaults, and its catalogue, each with its author. A choice
SHALL apply at once and be the same on every device of the person, and the next start SHALL show it from the first
frame, also without a network. When the mode is the device's and a chosen theme has a counterpart for the other side,
the app SHALL offer it.

#### Scenario: One theme by night

- **WHEN** the mode is the device's, a person chooses Nord for dark, and the device turns dark
- **THEN** the app shows Nord, and by day it shows what was chosen for light

#### Scenario: The pair

- **WHEN** a person chooses Solarized Light while dark is another family
- **THEN** the app offers Solarized Dark for dark, and nothing changes there until they accept

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks the API for the appearance, or changes it
- **THEN** the answer is 401, and the sign-in screen has OpenTodo's own look

#### Scenario: A wrong choice

- **WHEN** a dark theme is chosen for light, or a theme that does not exist
- **THEN** the answer is 400 and nothing changes

### Requirement: Themes made elsewhere

A person SHALL add a theme from a file exported by OpenTodo, from a pasted theme link or theme text, or by opening a
theme link at `/theme` on their server. The app SHALL show the themes first, with name, author, side, colours and how
many pairs of colours have low contrast, and SHALL add nothing before the person chooses. A theme SHALL be data only:
the app and the server SHALL accept and refuse the same documents as OpenTodo, and SHALL request no address found in a
link or in a theme. A theme already there SHALL be kept once. At most 20 SHALL be kept. Any theme SHALL be exported as a
file that OpenTodo reads.

#### Scenario: From OpenTodo

- **WHEN** a person exports a theme in OpenTodo and imports the file here
- **THEN** they see it, and "Add and use" shows Read in the same colours

#### Scenario: From the library

- **WHEN** a signed-out person opens a theme link at their server's `/theme` and signs in
- **THEN** Appearance opens with the theme to add, and the link is no longer in the address

#### Scenario: Not a theme

- **WHEN** a file holds a `url()` in place of a colour
- **THEN** the app says which key is wrong, the API answers 400, and nothing is kept

#### Scenario: Removing the theme in use

- **WHEN** a person removes a theme that a side uses
- **THEN** that side goes back to OpenTodo's look

### Requirement: Themes for agents and scripts

The API, MCP and `otr theme` SHALL list the themes and the choice, change the mode and each side, and add and remove a
person's own themes.

#### Scenario: From a terminal

- **WHEN** a person runs `otr theme nord`
- **THEN** Nord is the theme for dark, and an open app shows it when it is next looked at

### Requirement: An accent of one's own

A person SHALL be able to choose the accent, one of OpenTodo's nine in the app or any colour as `#rrggbb` on the API, MCP
and `otr`, or leave each theme its own, which is the default. It SHALL hold in every theme, light and dark, on every
device, and be made lighter or darker where text or buttons in it would be hard to read. Anything that is not a colour
SHALL be refused.

#### Scenario: Blue in every theme

- **WHEN** a person chooses blue and then changes the theme to Nord
- **THEN** buttons, links and the current place in the sidebar are blue in Nord too

#### Scenario: Back to the theme's

- **WHEN** they choose "From the theme"
- **THEN** each theme shows its own accent again
