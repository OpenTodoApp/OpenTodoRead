# memory Specification

## Purpose
A memory of what a person chose to keep: the full text of articles, kept for good, with highlights, notes and categories, found again by search, by category or by an agent.

## Requirements

### Requirement: Keeping

A signed-in person SHALL be able to keep an article they may see: a copy of its title, source name, address, safe
content and plain text that stays when the article or its source is gone. Keeping it again SHALL give the same kept
thing. A kept thing MAY be in a category and MAY have a note. Another person's memory SHALL NOT be visible or
changeable.

#### Scenario: Kept twice

- **WHEN** a person keeps an article, then keeps it again
- **THEN** there is one kept copy, and the article says it is kept

#### Scenario: Someone else

- **WHEN** another person asks for a kept thing by its id
- **THEN** the server answers 404

### Requirement: Highlights and notes

A person SHALL be able to highlight words of a kept text, with an optional note, change the note, and remove the
highlight. A highlight SHALL be refused unless its words are in the kept text; of several places, the one nearest
where the person saw it SHALL be kept.

#### Scenario: Words not in the text

- **WHEN** a person highlights words the kept text does not contain
- **THEN** the server refuses it with 400

### Requirement: Categories

A category SHALL be a path of up to 4 levels separated by "/", cleaned of extra spaces. The categories SHALL be listed
as paths, each with what it holds and what is below it, with a count of what is not placed yet. Each kept thing SHALL
say whether the person, a rule or an AI placed it.

#### Scenario: A tree

- **WHEN** one thing is kept in "Tecnologia/Database" and one is not placed
- **THEN** the categories are "Tecnologia" with 1 and "Tecnologia/Database" with 1, and 1 is not placed

### Requirement: Finding

The memory SHALL list newest first, a page at a time, each kept thing with its first highlight and how many highlights
and notes it has. Search SHALL find words in titles, texts, highlights and notes. A category SHALL list itself and what
is below it; "-" SHALL list what is not placed.

#### Scenario: Found by a note

- **WHEN** a person searches a word that is only in a note beside a highlight
- **THEN** the kept thing is listed

### Requirement: Memory for agents

Agents with a token SHALL be able to keep articles, search the memory, read a kept thing with its text and
highlights, list the categories, and place kept things in a category through MCP; what an agent places SHALL be marked
as placed by an AI.

#### Scenario: Placed by an agent

- **WHEN** an agent places a kept thing in "Scienza/Animali"
- **THEN** it is listed under "Scienza", marked as placed by an AI
