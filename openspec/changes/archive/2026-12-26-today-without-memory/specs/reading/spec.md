## MODIFIED Requirements

### Requirement: One layout for a phone and a computer

At 1280 px the sidebar and the list SHALL be side by side, with the article when the person chose so; below 1024 px the list SHALL be shown with the places in
the tab bar and the rest in a drawer the menu button opens, and an article SHALL replace the list with a Back button. On a
phone at most two rows of chrome SHALL come before the first article. The article's actions SHALL sit in a bar at the
bottom with their words (Keep, Highlight, Later), a line at the top SHALL say how far the article is read, and
a swipe from the left edge SHALL go back.

#### Scenario: A phone

- **WHEN** a person opens an article at 390 px and selects Back
- **THEN** the list is shown again where it was

#### Scenario: Back from the edge

- **WHEN** a person on a phone swipes from the left edge of an article to the right
- **THEN** the list is shown again where it was

#### Scenario: Next

- **WHEN** a person reaches the end of one of the five
- **THEN** the next one still to read is offered there
