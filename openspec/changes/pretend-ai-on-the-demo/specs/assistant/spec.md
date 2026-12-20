## ADDED Requirements

### Requirement: A pretend AI on the demo

On the public demo the AI SHALL be a built-in pretend model that answers from the given articles' own sentences,
reaches no network address, and says that it is the demo's. The demo's AI SHALL NOT be changed.

#### Scenario: A visitor asks

- **WHEN** a demo visitor asks a question that matches articles
- **THEN** the answer says it is the demo's and cites articles with their own sentences

#### Scenario: Settings

- **WHEN** a demo visitor opens Settings
- **THEN** it says that the AI is pretend on the demo
