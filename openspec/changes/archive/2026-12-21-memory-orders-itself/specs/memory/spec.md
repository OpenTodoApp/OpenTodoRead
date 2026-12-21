## ADDED Requirements

### Requirement: The memory orders itself

Every kept thing SHALL get a vector from the embedder the articles use. A kept thing that nobody placed SHALL be placed
beside the closest kept thing with a place, marked as placed by a rule; when none is close enough and an AI is set up,
the AI SHALL place it among the person's categories or in a short new one, marked as placed by an AI, reading the
article only as data. The reader SHALL try a kept thing once on its own; ordering on request SHALL try again what is
not placed. What a person placed SHALL never be moved.

#### Scenario: Beside something similar

- **WHEN** a person keeps a funding round in "Soldi/Startup" and then keeps another funding round without a place
- **THEN** the second is placed in "Soldi/Startup", marked as placed by a rule

#### Scenario: By the AI

- **WHEN** nothing kept is close to an article about SQLite and an AI is set up, and the person orders the memory
- **THEN** it is placed where the AI says, marked as placed by an AI

### Requirement: Related and echoes

A kept thing SHALL list the kept things closest to it, at most 5. An echo SHALL be a new article of the last 3 days,
from a source the person follows and not itself kept, close to something kept, at most 3 for each kept thing in a pass.
An article SHALL say which kept thing it follows up, and the five of today SHALL favour echoes and give it as their
reason. Echoes SHALL be listed newest first, each article once.

#### Scenario: News about something kept

- **WHEN** a new funding round arrives and the person kept another funding round
- **THEN** the new article says it follows up the kept one, and is among the echoes of the kept one

### Requirement: Ordering for agents and the CLI

Agents with a token SHALL be able to order the memory, read the kept things related to one with its echoes, and list
the echoes through MCP; the CLI SHALL do the same with `otr order`, `otr echoes` and `otr kept`.

#### Scenario: An agent tells what is new

- **WHEN** an agent lists the echoes
- **THEN** it gets each new article with the kept thing it follows up
