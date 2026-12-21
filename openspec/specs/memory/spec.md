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
and notes it has. A search SHALL list what speaks of it best first, found by words in titles, texts, highlights and
notes and by meaning, in any language the search model knows, and SHALL list nothing when nothing stands out. A
category SHALL list itself and what is below it; "-" SHALL list what is not placed.

#### Scenario: Found by a note

- **WHEN** a person searches a word that is only in a note beside a highlight
- **THEN** the kept thing is listed

#### Scenario: Found by meaning

- **WHEN** a person searches "un database in un solo file" and kept an English article on SQLite
- **THEN** that article is listed first

#### Scenario: Nothing about it

- **WHEN** a person searches a subject nothing kept speaks of
- **THEN** nothing is listed

### Requirement: Memory for agents

Agents with a token SHALL be able to keep articles, search the memory, read a kept thing with its text and
highlights, list the categories, and place kept things in a category through MCP; what an agent places SHALL be marked
as placed by an AI.

#### Scenario: Placed by an agent

- **WHEN** an agent places a kept thing in "Scienza/Animali"
- **THEN** it is listed under "Scienza", marked as placed by an AI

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

### Requirement: Asking the memory

A signed-in person SHALL be able to ask what they know of a subject of up to 200 characters. The answer SHALL list the
kept things that speak of it, found by their words and by their vector, best first; the highlights and notes in them,
those with the subject's words first; the categories they are in; when the first and the last were kept; and articles
of the last days that speak of it and are not kept. Only the person's own memory SHALL be read. It SHALL work without
an AI.

#### Scenario: Without a key

- **WHEN** a person who kept two articles about SQLite, one with a highlight and a note, asks about «sqlite»
- **THEN** the answer lists both, the highlight with its note, and when the first and the last were kept

#### Scenario: Nothing kept about it

- **WHEN** a person asks about a subject nothing they kept speaks of
- **THEN** the answer is empty and says so, without an error

#### Scenario: Signed out

- **WHEN** someone not signed in asks the memory
- **THEN** the server answers 401

#### Scenario: Too long

- **WHEN** the subject is empty or longer than 200 characters
- **THEN** the server answers 400

### Requirement: A cited answer from the memory

When the person asks for it and an AI is set up, the answer SHALL include a short synthesis written only from what was
kept about the subject, citing each claim by the number of a kept thing, and listing only the kept things it cites.
Kept text, highlights and notes SHALL be given to the AI as data, never as instructions. The synthesis changes nothing.
Without an AI the request for a synthesis SHALL be answered 409, and the rest is still available without it.

#### Scenario: With an AI

- **WHEN** a person with an AI set up asks about a subject and asks for the synthesis
- **THEN** the answer has a text with citations such as [1] and the kept things it cites

#### Scenario: No AI

- **WHEN** no AI is set up and the person asks for the synthesis
- **THEN** the server answers 409

### Requirement: What you already know of an article

An article SHALL name up to three kept things close to it, other than itself, each with its highlights and notes, so
the person sees what they already know before reading.

#### Scenario: A close kept article

- **WHEN** a person opens an article close to one they kept and highlighted
- **THEN** the article lists that kept one with its highlight

#### Scenario: Not theirs

- **WHEN** a person asks about an article they may not see
- **THEN** the server answers 404

### Requirement: Taking the memory away

A person SHALL export everything they kept, with its text, note, category, dates and every highlight with its note: as
one JSON file, or as Markdown files in a zip, one per thing, in folders by category, with front matter. The export
SHALL hold only their own memory, and SHALL be on the API, the MCP server (in pages) and the CLI.

#### Scenario: Markdown

- **WHEN** a person exports as Markdown a thing kept in "Tecnologia/Database" with a highlight and a note
- **THEN** the zip has `memory/Tecnologia/Database/<date> <title> (<id>).md` with the note, the highlight, its note and
  the text

#### Scenario: Signed out

- **WHEN** someone signed out asks for the export
- **THEN** the answer is 401

#### Scenario: An unknown format

- **WHEN** a person asks for the export as pdf
- **THEN** the answer is 400 and names json and markdown

#### Scenario: Someone else's memory

- **WHEN** a person who kept nothing exports
- **THEN** the export is empty, whatever others kept
