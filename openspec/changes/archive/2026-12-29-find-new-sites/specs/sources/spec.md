## ADDED Requirements

### Requirement: New sites from the web

A person SHALL write a subject and have the web searched for sites that write about it, with the search engine they set up
(see `settings`); without one nothing SHALL be searched, and the answer SHALL be 409 `no_engine`. Each site SHALL come with its name, its
address, what it says of itself, how much it writes, its latest articles and the sites that recommend it, and SHALL be shown as soon as it is
found. Only a site that can be followed and that wrote in the last four months SHALL be shown, never one the person follows or
refused, and at most 12. Nothing SHALL be followed by itself.
The search SHALL send the engine the subject and the language and nothing else about the person, and SHALL open the sites as any source:
no private address unless the owner allows it. The results of the engine SHALL not be stored. The same search SHALL be
in the API, over MCP and in `otr find`, and closed on the public demo.

#### Scenario: A subject

- **WHEN** a person with an engine searches "physics made simple"
- **THEN** sites about it appear one at a time, those that more pages recommend first in what is looked at, each with who recommends it

#### Scenario: Following one

- **WHEN** they press Follow on one
- **THEN** it is among their sources, and the row says so and leads to its articles

#### Scenario: Never again

- **WHEN** they put a site away
- **THEN** the row says that it will not be proposed again, with an Undo, and no later search proposes it

#### Scenario: Silent sites

- **WHEN** a recommended site has no feed, or wrote its last article a year ago
- **THEN** it is not shown

#### Scenario: The engine refuses

- **WHEN** the engine refuses the key, or the month's searches are finished
- **THEN** the answer says which of the two, and what was found before stays

#### Scenario: Signed out

- **WHEN** a request without a sign-in searches or refuses a site
- **THEN** the answer is 401

### Requirement: A subject where an address goes

Where Read asks for an address to follow, on the first screen and in Add a source, a person SHALL be able to write a subject
instead: the button SHALL say that it searches, and the search SHALL open in Explore. The public demo SHALL ask for an address alone.

#### Scenario: The first screen

- **WHEN** a person who follows nothing writes "astronomy" and presses Search
- **THEN** Explore opens and searches the web for sites about astronomy
