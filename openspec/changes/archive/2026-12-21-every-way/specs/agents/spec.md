## ADDED Requirements

### Requirement: Rules, later, questions and summaries for agents and scripts

An agent over MCP SHALL be able to list, preview, add, change and remove rules, read and dismiss suggested rules, ask a
question of the articles the person follows, and summarise an article; the question and the summary SHALL need an AI
and SHALL refuse without one. The CLI SHALL list, preview, add, change and remove rules and answer suggestions, list
what is put off and put articles off until tonight, tomorrow, the weekend, a time or someday, or take them back, label
and unlabel articles, summarise one, and fetch the sources now.

#### Scenario: A rule over MCP

- **WHEN** an agent previews a rule, adds it, changes it and removes it
- **THEN** the person's rules show each step, and removing it twice is refused as not found

#### Scenario: Later from the CLI

- **WHEN** a person runs `otr later -until tomorrow 7`
- **THEN** article 7 comes back among the unread tomorrow at 8 in their time

#### Scenario: A question without an AI

- **WHEN** an agent asks the articles a question and no AI is set up
- **THEN** the tool answers with an error saying no AI is set up
