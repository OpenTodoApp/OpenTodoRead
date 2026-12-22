## MODIFIED Requirements

### Requirement: Routes in the app

The app SHALL have a page of routes at `/routes`, reachable from the sidebar, where one field finds a route or opens one
under the words typed, and each route is a line that changes side at an article that contradicts it. In a route a person
SHALL be able to change its title, move a stop, say how it bears on the route and why, and take it out, all in place,
with a pointer, a finger or the keyboard. On the route's own line it SHALL
offer a few kept articles that could come next, the closest first, others when asked, and a search over what was kept;
with few kept articles it SHALL offer them all and neither. After two articles in a row it SHALL ask what they tell,
and what the person answers SHALL be shown under the route in the list. A route of more than eight stops SHALL fold what lies between the thoughts, the
contradictions, the explained stops and the last three. A person SHALL be able to walk a route one stop at a time. What
is taken out SHALL be possible to have back for a few seconds. Where the person asks for less motion, nothing SHALL
glide.

#### Scenario: Starting with two kept articles

- **WHEN** a person who kept two articles opens a route
- **THEN** both are offered under its title, with no search and nothing else to operate

#### Scenario: Going on

- **WHEN** a person adds an article offered on the line
- **THEN** it is the last stop of the route, and others are offered after it

#### Scenario: What they tell

- **WHEN** a person has put two articles one after the other and answers what they tell
- **THEN** the answer is the last stop, and the list shows it under the route's title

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
