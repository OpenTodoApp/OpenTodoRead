## MODIFIED Requirements

### Requirement: Reading later

A person SHALL put an article off until a time within a year, or until they have time. Putting it off SHALL make it
unread, also when it was opened before. While put off and unread it SHALL NOT be among the unread, nor be marked read by
"mark all read"; once its time comes it SHALL be among the unread again. Every unread article put off SHALL be listed
under Later until it is read or taken back, and the sidebar SHALL say how many there are. Opening an article that is
put off SHALL NOT mark it read; reaching the end of its text SHALL. The note after putting one off SHALL lead to Later.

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
