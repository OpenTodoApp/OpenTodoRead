## ADDED Requirements

### Requirement: Going on from where one stopped reading

Read SHALL remember the paragraph where a person stopped in an article and SHALL open the article there the next time,
on any device, whatever the size of its screen or text. Once the end of the text was in view it SHALL open from the start.
Another text of the article SHALL open from its start. A place reached without a network SHALL be kept and told to the
server later. The API, MCP and `otr` SHALL say the place and SHALL set it.

#### Scenario: On another device

- **WHEN** a person leaves an article at its tenth paragraph on the phone and opens it on the computer
- **THEN** its tenth paragraph is at the top of the text

#### Scenario: Read to the end

- **WHEN** a person reaches the end of an article and opens it again
- **THEN** it opens from the start

#### Scenario: Already reading

- **WHEN** the person scrolls before the text has arrived
- **THEN** they stay where they are

#### Scenario: Not a place

- **WHEN** a place is not a number of characters an article can have, or the article is not theirs to read
- **THEN** it is refused, and nothing changes

#### Scenario: Signed out

- **WHEN** someone signed out sets a place
- **THEN** the request is refused
