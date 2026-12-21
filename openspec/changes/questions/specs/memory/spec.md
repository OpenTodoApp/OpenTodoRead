## ADDED Requirements

### Requirement: Questions

A signed-in person SHALL be able to carry questions in their memory, each under a title of up to
200 characters: a question or just a subject, in any words. A question SHALL hold
steps in the order they were added: a kept article, with how it bears on the question (supports, deepens, contradicts,
or not said) and why; or a thought, what the person thinks from then on. A question SHALL need neither. What they think now SHALL be the last thought,
and earlier ones SHALL stay where they were. An article SHALL be in a question at most once, and in any number of
questions. The person SHALL be able to reword or remove a question, and to change or remove a step. Removing a question
SHALL remove nothing kept; forgetting a kept article SHALL take it out of its questions.

#### Scenario: Only a subject

- **WHEN** a person opens "French cooking" and adds an article without saying how it bears on it
- **THEN** both are kept as they are, and nothing asks them for an answer

#### Scenario: Changing one's mind

- **WHEN** a person writes what they think, adds a kept article that contradicts it, and writes what they think now
- **THEN** the question's answer is the second thought, and the first is still before the article

#### Scenario: Added twice

- **WHEN** a person adds to a question an article that is already in it
- **THEN** the server answers 409 and nothing changes

#### Scenario: Not well formed

- **WHEN** a title is empty or too long, or an article bears on it in a way that is not one of the three
- **THEN** the server answers 400

#### Scenario: Not there

- **WHEN** a person adds to a question that does not exist, or adds something they did not keep
- **THEN** the server answers 404

#### Scenario: Signed out

- **WHEN** someone not signed in asks for the questions
- **THEN** the server answers 401

### Requirement: What could continue a question

A question SHALL suggest up to 3 kept things that are not in it, close to its words or to the articles in it, and
nothing when none is close. For a kept thing, the questions SHALL be listed closest first, saying which it is already
in. Both SHALL work without an AI, and SHALL change nothing.

#### Scenario: A close kept article

- **WHEN** a question holds an article about a funding round and the person kept another
- **THEN** the question suggests the other

### Requirement: Questions for agents and in the export

Agents with a token SHALL be able to list, read, open, reword and remove questions, and to add, change and remove their
steps, through MCP; the CLI SHALL do the same with `otr questions`. What an agent adds SHALL be marked as added by an AI
until the person changes it, and the person SHALL be able to remove it. The memory's export SHALL hold every question
with its steps: in the JSON file, and as one Markdown file each in the zip.

#### Scenario: Added by an agent

- **WHEN** an agent adds an article to a question
- **THEN** the step is marked as added by an AI

#### Scenario: Exported

- **WHEN** a person with a question exports the memory as Markdown
- **THEN** the zip has a file for it in `questions/` with the answer, the articles and the earlier thoughts
