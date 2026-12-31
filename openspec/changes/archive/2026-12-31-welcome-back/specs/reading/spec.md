## ADDED Requirements

### Requirement: Coming back after days away

When a person opens Today more than three days after they last did or did anything with an article, the five SHALL be
chosen anew from all that arrived since then: news that more sources wrote about SHALL weigh more, up to ten, and an
article that is the only one its source brought in that time SHALL weigh more and say so. Today SHALL then welcome them
back and say of how many days the five are, SHALL offer what they had left halfway before they went, and its five more
SHALL be the next best of the same days. A request by an agent, a script, the phone's widget or the app's copy for
reading offline SHALL not count as the person coming back. After 16 hours Today SHALL be as on any day.

Today SHALL then offer, at its end, to skip the rest: every article that arrived while they were away and that nobody
touched SHALL be skipped, except the five, the articles on the same news as them, what is put off, opened, kept or put
in a collection by hand, and the episodes of podcasts. It SHALL say how many they were only once done, and SHALL be
undone for a while. Nothing SHALL be skipped unless the person asks.

The person SHALL be able to turn all this off in Settings, through the API, over MCP and with `otr`. The API, MCP and
`otr` SHALL say the period, SHALL choose the five from a number of days that is given, from 1 to 365, and SHALL skip the
rest and undo it.

#### Scenario: Back after nine days

- **WHEN** a person opens Read nine days after they last did, and eight days ago six of their sources wrote about the
  same news
- **THEN** Today welcomes them back, says that the five are of the last nine days, and that news is among them once

#### Scenario: A weekend

- **WHEN** a person comes back after two days
- **THEN** Today is as on any day

#### Scenario: An agent looked meanwhile

- **WHEN** an agent or the widget asked for the five every day while the person was away
- **THEN** the person is still welcomed back, with five chosen from the whole time

#### Scenario: Skipping the rest

- **WHEN** they skip the rest
- **THEN** the articles of those days leave what is to read, except the five, what they put off and what they had begun,
  and a note says how many they were and takes it back

#### Scenario: The next day

- **WHEN** they open Read the next morning
- **THEN** the greeting and the five are as on any day

#### Scenario: Turned off

- **WHEN** the person turned it off and comes back after nine days
- **THEN** Today is as on any day

#### Scenario: Nobody was away

- **WHEN** a request skips the rest while there is no such period
- **THEN** the answer is 409 and nothing changes

#### Scenario: Signed out

- **WHEN** a request without a sign-in skips the rest
- **THEN** the answer is 401 and nothing changes
