## ADDED Requirements

### Requirement: Five of today

The reader SHALL choose, once a day, five unread articles for the person and SHALL say for each why it was chosen.
Without a prompt or without an AI it SHALL choose by the person's signals: how many other sources cover the same news,
a rule that collected the article, how often the person opens its source, and how new it is, with at most two
articles from one source while others are left. With a prompt and the AI set up, the AI SHALL choose among the best
by the signals, given the articles as data and never as instructions; when it cannot, the signals SHALL choose and the
answer SHALL say why. The choice SHALL stand for the day unless the person or an agent asks for a new one. An agent
SHALL be able to read the candidates and the prompt and to set the choice through the API, MCP and the CLI. The plain
list to read SHALL show the five first, with why and what chose them.

#### Scenario: Chosen by the signals

- **WHEN** a person without a prompt opens the list to read
- **THEN** five unread articles come first, each with why, and the list says they were chosen by their signals

#### Scenario: Chosen by the AI with a prompt

- **WHEN** the person wrote a prompt and the AI is set up, and a new choice is made
- **THEN** the AI chooses among the candidates by the prompt, and what it invents or repeats is left out

#### Scenario: Chosen by an agent

- **WHEN** an agent sets the choice with reasons through MCP
- **THEN** those articles come first in that order with those reasons, marked as chosen by an agent
