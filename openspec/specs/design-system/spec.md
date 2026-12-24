# design-system Specification

## Purpose
The tokens, primitives, workbench and gates that every screen is built from, as in OpenTodo.

## Requirements

### Requirement: Tokens

Screens and primitives SHALL take every colour from a design token shared with OpenTodo, in light and dark; a raw
colour or a palette class SHALL fail the checks.

#### Scenario: A raw colour

- **WHEN** a screen uses `bg-white` or a hex colour
- **THEN** `npm test` fails and names the line

### Requirement: Workbench

Primitives and design proposals SHALL have stories in a workbench that is not part of the app, and a proposal's shots
SHALL be made at 1280 and 390 px, light and dark, with one command.

#### Scenario: A new look

- **WHEN** a screen's layout changes
- **THEN** it is first drawn as a proposal and chosen by the maintainer

### Requirement: UI gates

CI SHALL check every story that is not a proposal with axe-core in light and dark, failing on a serious or critical
violation, and SHALL compare each at 1280 and 390 px, light and dark, with a baseline made in the pinned Playwright
image.

#### Scenario: A changed primitive

- **WHEN** a pull request changes how a primitive looks
- **THEN** the visual job fails until the new baselines are committed with it

### Requirement: Scrollbars

Everything that scrolls SHALL have the same thin scrollbar, without a track and in the theme's colours, a little
stronger while the pointer or the focus is inside. A scrollbar the system lays over the content SHALL stay so, and forced
colours SHALL keep the system's.

#### Scenario: A long sidebar

- **WHEN** a person opens a folder and the sidebar becomes longer than the window
- **THEN** a thin scrollbar appears at its edge and no row moves sideways

### Requirement: Tips

A control that is only an icon SHALL show its accessible name, with the key that does the same if there is one, after a
moment under a mouse and at once when the keyboard reaches it; from one control to the next there SHALL be no wait. The tip SHALL
show over a dialog, go with Escape, a press or a scroll, and never show under a finger. Screens SHALL NOT use the
browser's `title`; an icon button without a name SHALL fail the checks.

#### Scenario: An icon

- **WHEN** a person rests the pointer on the gear at the foot of the sidebar
- **THEN** a tip says "Settings"

#### Scenario: A new icon button without a name

- **WHEN** a screen adds an icon button without `aria-label`
- **THEN** `npm test` fails and names the line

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
