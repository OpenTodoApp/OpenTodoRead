## ADDED Requirements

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
