## ADDED Requirements

### Requirement: The five explain themselves

Each of the five of today SHALL list the signals that chose it, each with a sentence a person can read and its weight.
The five SHALL say which article comes next when one is refused, and how many articles and sources came out in the last
day. A person SHALL weigh each signal from off (0) to much more (2), and the weights SHALL change the next choice. "How
I choose" SHALL show the weights, what the thumbs taught per source, and the AI prompt. All of it SHALL be on the API,
the MCP server and the CLI.

#### Scenario: Why this one

- **WHEN** a person asks why an article is among the five
- **THEN** they see its signals as bars with a sentence each, and what a thumb up or down would change

#### Scenario: Turning a signal off

- **WHEN** a person sets "Newest" to off
- **THEN** recency no longer counts in the next choice, and "How I choose" shows it off

#### Scenario: A weight out of range

- **WHEN** an agent sets a signal to 3 or names an unknown signal
- **THEN** the request is refused with a reason

#### Scenario: The end of the day

- **WHEN** the five are read, put off or skipped
- **THEN** the page shows how many were read, the minutes, what was kept and what was learned, and asks whether to stop
  or take five more
