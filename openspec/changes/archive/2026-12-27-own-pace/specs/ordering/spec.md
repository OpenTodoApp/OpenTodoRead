## MODIFIED Requirements

### Requirement: Proposed rules

The reader SHALL propose, without a model, to mark read the articles of a source with a word in the title when, in
the last 30 days, at least five such articles were marked read without being opened and none was opened. A person
SHALL accept a proposal, which makes the rule, or decline it, after which it is not proposed again. A person SHALL be able to turn off, for every device, all that the app proposes above a list (these
rules and what the corrections of the five suggest), in Settings › Appearance, through the API, over MCP and with `otr`; the API
SHALL still give the proposals to who asks for them.

#### Scenario: Skipped and never opened

- **WHEN** a person marks read without opening six articles of one source with "Sponsor" in the title
- **THEN** a proposal to mark them read from now on is shown

#### Scenario: Declined

- **WHEN** a person declines a proposal
- **THEN** it is not proposed again

#### Scenario: Never asked

- **WHEN** a person turns the suggestions off
- **THEN** no list proposes a rule, or more or fewer of a source, until they turn them on
