## ADDED Requirements

### Requirement: Depth and tones of the sidebar

From 1024 px the content SHALL be one sheet laid on the sidebar's column, which is a step behind it and takes a trace of
the theme's accent. In the sidebar the current place SHALL stand on more of the accent, with its icon in the accent, and
what has nothing unread SHALL be quieter than what has. The icons of folders, watchers and collections SHALL have a hue of
their own. Every colour SHALL come from the theme in use.

#### Scenario: A theme

- **WHEN** a person chooses Dracula
- **THEN** the sidebar is darker than the content and the current place is marked in Dracula's purple

#### Scenario: Nothing new

- **WHEN** a source has no unread article and the one after it has three
- **THEN** the name of the first is quieter than the name of the second
