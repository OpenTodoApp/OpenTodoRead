## ADDED Requirements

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
