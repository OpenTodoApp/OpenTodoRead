## MODIFIED Requirements

### Requirement: Rules in a sentence

Where an AI is set up, a person SHALL write a rule as a sentence of up to 500 characters on the rules page, and an agent or a script
through the API and `otr`. The model SHALL turn it into conditions and actions, naming only sources, folders and collections that are
there or a new collection, which SHALL be checked like any rule and shown in the builder with what they would take. What the sentence asks
for and the rule does not do SHALL be said. Nothing SHALL be saved until the person saves it. Without an AI the page SHALL NOT mention
sentences, and every condition but the one on what an article is about SHALL be there.

#### Scenario: A draft is not a rule yet

- **WHEN** an agent sends "mark read funding rounds from News"
- **THEN** a rule for the source News, action read, is returned, and the list of rules is unchanged

#### Scenario: More than a rule can do

- **WHEN** a person writes "hide gossip and ring a bell"
- **THEN** the builder opens with the rule for gossip, and says that the bell is not in it

#### Scenario: Not a rule

- **WHEN** a person writes "hello"
- **THEN** the page says that it does not read as a rule, and keeps the sentence
