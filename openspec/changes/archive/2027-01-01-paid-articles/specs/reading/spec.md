## ADDED Requirements

### Requirement: Articles behind a paywall

When Read reads an article's page it SHALL note whether the page declares, as sites do for search engines, that the article is for those
who pay. An article declared so SHALL have a mark in the lists and beside its date, also for who cannot see it, and the API, MCP and `otr` SHALL say it. Read SHALL
NOT guess it from anything else, SHALL NOT mark an article whose page nobody read, and SHALL NOT try to get around a paywall.

#### Scenario: A page that says so

- **WHEN** a person opens a cut article whose page declares `isAccessibleForFree` false
- **THEN** the article says that it is behind a paywall, in the list too

#### Scenario: Only a button

- **WHEN** a page has a button to subscribe and declares nothing
- **THEN** the article has no mark

#### Scenario: Signed out

- **WHEN** a request without a sign-in asks for an article
- **THEN** the answer is 401 and it does not say whether it is paid
