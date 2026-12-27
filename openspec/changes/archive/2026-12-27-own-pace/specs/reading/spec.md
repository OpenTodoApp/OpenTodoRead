## MODIFIED Requirements

### Requirement: Five at a time

The list of unread articles SHALL show five articles at a time, and its header SHALL say how many are in view of how
many are unread. After the five it SHALL ask whether the person is done or wants to continue: continuing SHALL show
the next five, and stopping SHALL hide the list for the rest of the person's day on that device until they resume.
The count of unread SHALL leave out what is put off, as the list does. The next five SHALL include
articles that arrived since the list was read. When none is left, it SHALL say so and SHALL NOT offer the next five.
The articles not in view SHALL stay unread and the pause SHALL say how many there are. A search, a watcher and the
other lists SHALL show every article. A person SHALL be able to turn the stops off, for every device, in Settings › Appearance, through the
API, over MCP and with `otr`: a list to read then SHALL show every unread article, with no question, and Today SHALL stay five.

#### Scenario: Five, then a question

- **WHEN** a person with twelve unread articles opens the list to read
- **THEN** five are in view, the header says "5 of 12", and after them the list asks "Done, or keep going?" and says
  the other seven stay

#### Scenario: Enough for today

- **WHEN** the person chooses "Enough for today"
- **THEN** the list is hidden until they choose to keep going, and no article is marked read

#### Scenario: Nothing left

- **WHEN** a person has gone through the five and every other unread article is put off
- **THEN** the page says that this was everything, and does not offer five more

#### Scenario: Without stops

- **WHEN** a person turns the stops off and opens a source with twelve unread articles
- **THEN** all twelve are in the list, and nothing asks whether to go on
