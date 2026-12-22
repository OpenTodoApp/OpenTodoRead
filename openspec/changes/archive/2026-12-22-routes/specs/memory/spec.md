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

A route SHALL suggest kept things that are not in it as ways on, spread over the whole memory from the closest to the
farthest and finer near the start; the closest are those that speak of its words or are close to an article in it. For a kept thing, the routes SHALL be listed closest first, saying which it is already
in. Both SHALL work without an AI, and SHALL change nothing.

#### Scenario: A close kept article

- **WHEN** a route holds an article about a funding round and the person kept another
- **THEN** the route suggests the other first

#### Scenario: Moving a step

- **WHEN** a person moves the last thought before an article, and another thought is now the last
- **THEN** what they think now is that other thought

### Requirement: Routes in the app

The app SHALL have a page of routes at `/routes`, reachable from the sidebar, where one field finds a route or opens one
under the words typed, and each route is a line that changes side at an article that contradicts it. In a route a person
SHALL be able to change its title, move a stop, say how it bears on the route and why, and take it out, all in place,
with a pointer, a finger or the keyboard. It SHALL offer one kept article at a time to go on with, and a control from
near to far that chooses which. A route of more than eight stops SHALL fold what lies between the thoughts, the
contradictions, the explained stops and the last three. A person SHALL be able to walk a route one stop at a time. What
is taken out SHALL be possible to have back for a few seconds. Where the person asks for less motion, nothing SHALL
glide.

#### Scenario: Going on

- **WHEN** a person moves the control and adds the article shown
- **THEN** it is the last stop of the route, and another article is offered

#### Scenario: Contradicting

- **WHEN** a person drags a stop across the line, or presses the arrow towards the other side on its handle
- **THEN** it contradicts the route, and the line turns there

#### Scenario: Taken out by mistake

- **WHEN** a person takes out a stop and undoes it
- **THEN** it is in its place again, with how it bears on the route and why

#### Scenario: A route removed by mistake

- **WHEN** a person removes a route and undoes it before the message goes
- **THEN** the route is as it was, and the server was never asked to remove it

#### Scenario: Continuing from an article

- **WHEN** a person keeps an article and has a route
- **THEN** the closest routes are offered, one touch adds the article to one, and another takes it back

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
