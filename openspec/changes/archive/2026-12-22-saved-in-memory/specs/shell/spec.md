## MODIFIED Requirements

### Requirement: Sidebar

On a wide screen the app SHALL show a sidebar with the logo and the app's name at its top, its places in
three groups (Today, Later and Everything; Memory and Routes; Sources and Statistics), then the watchers, what is talked
about, the sources in their folders and the labels, and the person's account,
the settings and the running version at its foot. On a narrow screen the logo SHALL open the same sidebar as a drawer,
and choosing a place SHALL close it. Today SHALL count the five still to decide, and Everything all that is unread.

#### Scenario: The logo is in sight

- **WHEN** a person opens the app on a computer
- **THEN** the logo and the name are at the top of the sidebar, without opening anything

#### Scenario: A source

- **WHEN** a person chooses a source in the sidebar
- **THEN** the list shows that source's unread articles and the source is marked as the current place

#### Scenario: On a phone

- **WHEN** a person taps the logo and then Later
- **THEN** the drawer closes and the list shows the articles put off
