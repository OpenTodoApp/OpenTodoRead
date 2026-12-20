## ADDED Requirements

### Requirement: Building a rule

A person SHALL build a rule on the rules page without a model: words, where, source and action, and SHALL see, before
saving, how many articles of the last 30 days it would have matched and the newest of them. A preview SHALL NOT save
or change anything. A person SHALL change a saved rule; the changed rule SHALL act on their unread articles like a new
one.

#### Scenario: Seeing before saving

- **WHEN** a person types "go" for the title while building a rule
- **THEN** the page says how many recent articles it would take and lists the newest, and no rule exists yet

#### Scenario: Changing a rule

- **WHEN** a person changes a rule's words to match an unread article
- **THEN** the rule is saved with the new words and that article is acted on
