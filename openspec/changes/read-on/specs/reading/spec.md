## ADDED Requirements

### Requirement: From an article to the next
An article opened from a list SHALL have beside Back a way to the next one of that list and to the one before, in the order of the list, with the
number of those left to read there when the list is of everything unread, a folder or a source. On a phone a swipe to the left SHALL open the next and
one to the right the one before, but not where something scrolls sideways, with words selected, nor in pages, which the swipe turns. A long
list SHALL go on by itself. Going on or back SHALL leave the article as it is, unless the person turned on, through the app, the API, MCP or
`otr`, that going on marks it read; going back SHALL never mark anything.

#### Scenario: On a phone
- **WHEN** a person opens the first unread article and swipes left three times
- **THEN** the fourth is open, and none of the others was marked read

#### Scenario: Marking on the way
- **WHEN** a person who turned it on goes to the next article and then back
- **THEN** the first is read, and the second is as it was

#### Scenario: Code that is wider than the screen
- **WHEN** a person scrolls a wide block of code sideways with a finger
- **THEN** the article stays

### Requirement: Deciding opens the next
Read, Later and Skip in an article SHALL open the next one still to read, and with none left SHALL go back to the list. Keep, and taking a decision
back, SHALL stay. The person SHALL be able to have them go back to the list each time, by a switch that is the same on every device.

#### Scenario: Through a list
- **WHEN** a person skips the open article of a folder with three unread
- **THEN** the next one is open, and two are left

#### Scenario: The last
- **WHEN** they read the last one
- **THEN** the list is shown, and says that nothing is left

#### Scenario: Back to the list
- **WHEN** a person who turned it off presses Later
- **THEN** the list is shown again where it was

## MODIFIED Requirements

### Requirement: One layout for a phone and a computer

At 1280 px the sidebar and the list SHALL be side by side, with the article when the person chose so; below 1024 px the list SHALL be shown with the places in
the tab bar and the rest in a drawer the menu button opens, and an article SHALL replace the list with a Back button. On a
phone at most two rows of chrome SHALL come before the first article. The article's actions SHALL sit in a bar at the
bottom with their words (Keep, Highlight, Later, Read), a line at the top SHALL say how far the article is read, and
a swipe from the left edge SHALL go back. Read SHALL mark the article read and go on as "Deciding opens the next" says; on an article that is
read already it SHALL show so, and pressing it SHALL make it unread and stay.

#### Scenario: A phone

- **WHEN** a person opens an article at 390 px and selects Back
- **THEN** the list is shown again where it was

#### Scenario: Back from the edge

- **WHEN** a person on a phone swipes from the left edge of an article to the right
- **THEN** the list is shown again where it was

#### Scenario: Read from the bar

- **WHEN** a person on a phone opens the last article under To read and presses Read
- **THEN** the library is shown again, and the article says that it was read today

#### Scenario: Next

- **WHEN** a person reaches the end of one of the five
- **THEN** the next one still to read is offered there
