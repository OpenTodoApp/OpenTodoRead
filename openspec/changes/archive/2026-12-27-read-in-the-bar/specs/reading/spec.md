## MODIFIED Requirements

### Requirement: One layout for a phone and a computer

At 1280 px the sidebar and the list SHALL be side by side, with the article when the person chose so; below 1024 px the list SHALL be shown with the places in
the tab bar and the rest in a drawer the menu button opens, and an article SHALL replace the list with a Back button. On a
phone at most two rows of chrome SHALL come before the first article. The article's actions SHALL sit in a bar at the
bottom with their words (Keep, Highlight, Later, Read), a line at the top SHALL say how far the article is read, and
a swipe from the left edge SHALL go back. Read SHALL mark the article read and go back to the list; on an article that is
read already it SHALL show so, and pressing it SHALL make it unread and stay.

#### Scenario: A phone

- **WHEN** a person opens an article at 390 px and selects Back
- **THEN** the list is shown again where it was

#### Scenario: Back from the edge

- **WHEN** a person on a phone swipes from the left edge of an article to the right
- **THEN** the list is shown again where it was

#### Scenario: Read from the bar

- **WHEN** a person on a phone opens an article under Later and presses Read
- **THEN** the list is shown again, without that article

#### Scenario: Next

- **WHEN** a person reaches the end of one of the five
- **THEN** the next one still to read is offered there

### Requirement: Reading later

A person SHALL put an article off until a time within a year, or until they have time. Putting it off SHALL make it
unread, also when it was opened before. While put off and unread it SHALL NOT be among the unread, nor be marked read by
"mark all read"; once its time comes it SHALL be among the unread again. Every unread article put off SHALL be listed
under Later until it is read or taken back. Opening an article that is
put off SHALL NOT mark it read; reaching the end of its text SHALL. What was read SHALL be gone from Later when the person
goes back to it, without loading it again. The note after putting one off SHALL lead to Later.

#### Scenario: Back tonight

- **WHEN** a person puts an article off until 19:00
- **THEN** it leaves the unread and is under Later, and from 19:00 it is among the unread again

#### Scenario: When there is time

- **WHEN** a person puts an article off until they have time
- **THEN** it stays under Later, and not among the unread, until it is read or taken back

#### Scenario: Opened, then put off

- **WHEN** a person opens an article and then puts it off until they have time
- **THEN** it is unread and under Later, and undoing it makes it read as it was

#### Scenario: Opened from Later

- **WHEN** a person opens an article under Later, reads half of it and goes back
- **THEN** it is still under Later, and leaves it once they reach its end, mark it read or skip it
