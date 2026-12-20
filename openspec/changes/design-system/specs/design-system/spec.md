## ADDED Requirements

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
