## MODIFIED Requirements

### Requirement: Correcting the five

Every article SHALL offer "more like this" and "less like this", in every list and on its page, and SHALL show which was
given; the same one again SHALL take it back. A "less" on one of the five of today SHALL give the article's place to
the best candidate left; on any other article it SHALL leave the list as it is. A refused article SHALL NOT be
chosen again. Corrections SHALL weigh on the next choices, and the AI choosing by the person's prompt SHALL receive the recent corrections as data. The corrections
SHALL produce proposals the person answers yes or no, each asked once: more or fewer from a source, and a rule that
marks read the articles with a word the person keeps refusing. With the AI set up, the person SHALL be able to get
their prompt rewritten with what the corrections say, as a draft they choose to keep. Corrections, proposals and the
draft SHALL be available through the API, MCP and the CLI.

#### Scenario: Less like this

- **WHEN** a person says "less like this" on one of today's five
- **THEN** another article takes its place, and the refused one is not chosen again

#### Scenario: A rule proposed

- **WHEN** the person refused two articles with the same word in the title and wanted none with it
- **THEN** a proposal asks whether to mark such articles read from now on, and yes adds the rule

#### Scenario: A source proposed

- **WHEN** the person refused two more articles of a source than they wanted
- **THEN** a proposal asks whether to choose fewer from it, and yes lowers its weight in the choice

#### Scenario: A thumb on any article

- **WHEN** a person says "less like this" on an article that is not among the five
- **THEN** it stays in the list with its thumb shown, the five do not change, and it is not chosen for the next ones
