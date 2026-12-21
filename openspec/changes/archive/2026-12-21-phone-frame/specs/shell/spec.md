## ADDED Requirements

### Requirement: Phone tab bar

Below 1024 px the app SHALL show a floating bar at the bottom, as OpenTodo's, with Today, Everything, Memory and
Sources, the current one marked, and a round button that opens the search, which also asks the AI when it is set up.
The bar SHALL hide while an article is open and leave room under the content so nothing is hidden behind it. The logo
SHALL still open the sidebar as a drawer, for watchers, collections and the settings.

#### Scenario: Going to the memory

- **WHEN** a person on a phone taps Memory in the bar
- **THEN** the memory is shown and Memory is the marked tab

#### Scenario: Searching from the bar

- **WHEN** a person on a phone taps the round button
- **THEN** the search field shows at the top of the list with the keyboard on it

#### Scenario: Reading hides the bar

- **WHEN** a person on a phone opens an article
- **THEN** the bar is not shown until they go back
