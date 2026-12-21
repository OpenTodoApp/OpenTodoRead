## ADDED Requirements

### Requirement: The sidebar's width

On a wide screen a person SHALL be able to change the sidebar's width between 13 and 22.5 rem by dragging its edge, with
the keyboard or with a click, and to fold it to a strip of icons with a button on its edge or `[`. The strip SHALL keep
the search, the destinations and the settings, each with its name for a screen reader and as a tooltip. The choice
SHALL be kept on the device. The drawer on a narrow screen SHALL not change.

#### Scenario: Folding the sidebar

- **WHEN** a person presses `[` and opens Read again later on the same device
- **THEN** the sidebar is a strip of icons both times, and the button on its edge opens it

#### Scenario: Typing a bracket

- **WHEN** a person types `[` in the search field
- **THEN** the character is typed and the sidebar does not change
