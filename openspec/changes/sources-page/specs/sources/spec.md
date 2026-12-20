## ADDED Requirements

### Requirement: Managing sources

The settings SHALL list every source the person follows with its folder and the outcome of its last fetch, and SHALL let
the person fetch it now, rename it, move it to a folder and unfollow it. Unfollowing SHALL ask for a second click.

#### Scenario: A failing source

- **WHEN** a source could not be fetched
- **THEN** its row says so in one line, with the whole reason on hover, and offers to fetch it now

#### Scenario: Moving a source

- **WHEN** a person edits a source and gives it the folder Languages
- **THEN** the source is listed under Languages in the sidebar
