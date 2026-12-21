## ADDED Requirements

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
