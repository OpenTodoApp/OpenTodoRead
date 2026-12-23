## ADDED Requirements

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
