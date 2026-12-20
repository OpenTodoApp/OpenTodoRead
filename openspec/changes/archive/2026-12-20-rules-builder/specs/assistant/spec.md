## MODIFIED Requirements

### Requirement: Rules in a sentence

An agent or a script SHALL be able to write a rule as a sentence through the API; the model SHALL turn it into a rule
of words, field, source and action, which SHALL be checked like any rule and returned, and SHALL NOT be saved until it
is added. The rules page SHALL NOT use a model.

#### Scenario: A draft is not a rule yet

- **WHEN** an agent sends "mark read funding rounds from News"
- **THEN** a rule for the source News, action read, is returned, and the list of rules is unchanged
