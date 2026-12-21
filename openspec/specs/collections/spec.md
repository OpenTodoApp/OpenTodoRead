# collections Specification

## Purpose
The collections the AI fills: what it puts in them, the rare ones it makes, and how a person keeps or takes off what it did.

## Requirements

### Requirement: The AI puts articles in collections

When the owner has configured a model and turned collecting on, the server SHALL read each new article of the sources
followed that is in no collection, once, and put it in at most two of the person's collections, or in none when none
clearly fits. With collecting off or no model, no article SHALL be sent. A person or an agent SHALL also be able to ask
for given articles. The articles and the names SHALL reach the model as material, and a collection it names that does
not exist SHALL be ignored.

#### Scenario: A collection that fits

- **WHEN** the person has the collection "Databases" and a new article is about SQLite
- **THEN** the article is in "Databases", marked as put there by the AI

#### Scenario: Collecting off

- **WHEN** a model is configured and collecting is off
- **THEN** no article is sent to the model

### Requirement: New collections are rare and temporary

The AI SHALL make a collection only when none fits and at least two articles read together ask for it, or when asked for
one article, and at most two in a day. A collection the AI made SHALL be marked as temporary until the person keeps
it, puts an article in it or names it in a rule. A temporary collection the person emptied SHALL NOT be made again by the
AI.

#### Scenario: Two articles on a new subject

- **WHEN** two new articles fit no collection and the model proposes "Space" for both
- **THEN** both are in "Space", which is temporary

#### Scenario: One article on a new subject

- **WHEN** only one new article of those read together asks for a new collection
- **THEN** no collection is made

#### Scenario: Refused

- **WHEN** the person takes the last article out of a temporary collection
- **THEN** the collection is gone, and the AI does not make it again

### Requirement: Taking off what the AI put

A person SHALL take an article out of every collection the AI put it in with one action, on the app, the API, MCP and the
CLI. Collections the person or a rule put it in SHALL stay, and the AI SHALL NOT put it back unless asked.

#### Scenario: One button

- **WHEN** an article is in "Weekend" by the person and in "Databases" and "Space" by the AI, and the person chooses to
  remove the AI's
- **THEN** it is only in "Weekend"

### Requirement: Telling them apart

An article SHALL show which of its collections the AI put it in, and a temporary collection SHALL look different, with a
dashed outline, wherever its chip is shown; the sidebar SHALL mark it too, and its list SHALL offer to keep it.

#### Scenario: Keeping

- **WHEN** a person opens a temporary collection and chooses to keep it
- **THEN** it looks like any other collection
