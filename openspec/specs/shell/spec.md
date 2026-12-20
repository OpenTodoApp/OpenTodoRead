# shell Specification

## Purpose
The app's frame: the sidebar with the logo always in sight, and the drawer on a phone.

## Requirements

### Requirement: Sidebar

On a wide screen the app SHALL show a sidebar with the logo and the app's name at its top, the places to read
(edition, unread, saved, everything, what is talked about, sources in their folders, labels) and the person's account,
the settings and the running version at its foot. On a narrow screen the logo SHALL open the same sidebar as a drawer,
and choosing a place SHALL close it.

#### Scenario: The logo is in sight

- **WHEN** a person opens the app on a computer
- **THEN** the logo and the name are at the top of the sidebar, without opening anything

#### Scenario: A source

- **WHEN** a person chooses a source in the sidebar
- **THEN** the list shows that source's unread articles and the source is marked as the current place

#### Scenario: On a phone

- **WHEN** a person taps the logo and then Saved
- **THEN** the drawer closes and the list shows the saved articles
