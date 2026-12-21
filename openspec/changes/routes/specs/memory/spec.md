## ADDED Requirements

### Requirement: Routes

A signed-in person SHALL be able to carry routes in their memory, each under a title of up to
200 characters: a question or just a subject, in any words. A route SHALL hold
steps in the person's order, a new one at the end: a kept article, with how it bears on the route (supports, deepens, contradicts,
or not said) and why; or a thought, what the person thinks from then on. A route SHALL need neither. What they think now SHALL be the last thought,
and earlier ones SHALL stay where they were. An article SHALL be in a route at most once, and in any number of
routes. The person SHALL be able to reword or remove a route, and to change, move or remove a step. Removing a route
SHALL remove nothing kept; forgetting a kept article SHALL take it out of its routes.

#### Scenario: Only a subject

- **WHEN** a person opens "French cooking" and adds an article without saying how it bears on it
- **THEN** both are kept as they are, and nothing asks them for an answer

#### Scenario: Changing one's mind

- **WHEN** a person writes what they think, adds a kept article that contradicts it, and writes what they think now
- **THEN** the route's answer is the second thought, and the first is still before the article

#### Scenario: Added twice

- **WHEN** a person adds to a route an article that is already in it
- **THEN** the server answers 409 and nothing changes

#### Scenario: Not well formed

- **WHEN** a title is empty or too long, or an article bears on it in a way that is not one of the three
- **THEN** the server answers 400

#### Scenario: Not there

- **WHEN** a person adds to a route that does not exist, or adds something they did not keep
- **THEN** the server answers 404

#### Scenario: Signed out

- **WHEN** someone not signed in asks for the routes
- **THEN** the server answers 401

### Requirement: What could continue a route

A route SHALL suggest up to 3 kept things that are not in it as ways on: one near (close to its words or to the
articles in it, and none when none is close), one to the side (close to its last article, in another category) and one
far (little in common with its last article). A person SHALL be able to turn to other ways. For a kept thing, the routes SHALL be listed closest first, saying which it is already
in. Both SHALL work without an AI, and SHALL change nothing.

#### Scenario: A close kept article

- **WHEN** a route holds an article about a funding round and the person kept another
- **THEN** the route suggests the other as near

#### Scenario: Moving a step

- **WHEN** a person moves the last thought before an article, and another thought is now the last
- **THEN** what they think now is that other thought

### Requirement: Routes for agents and in the export

Agents with a token SHALL be able to list, read, open, reword and remove routes, and to add, change and remove their
steps, through MCP; the CLI SHALL do the same with `otr routes`. What an agent adds SHALL be marked as added by an AI
until the person changes it, and the person SHALL be able to remove it. The memory's export SHALL hold every route
with its steps: in the JSON file, and as one Markdown file each in the zip.

#### Scenario: Added by an agent

- **WHEN** an agent adds an article to a route
- **THEN** the step is marked as added by an AI

#### Scenario: Exported

- **WHEN** a person with a route exports the memory as Markdown
- **THEN** the zip has a file for it in `routes/` with the answer, the articles and the earlier thoughts
