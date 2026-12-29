## ADDED Requirements

### Requirement: A queue

A person SHALL line up episodes, and articles that a voice can say, to hear one after the other: next to what plays, at the end, or a whole
podcast, collection or search in its order. The queue SHALL hold up to 500, each once, and SHALL be the same on every device. It SHALL have a
page, reached from the podcasts and from the player, that says how many there are and how long they take at the speed chosen, and where each is moved,
by pointer, finger or keyboard, or taken out. Emptying it SHALL be asked about first. Episodes and articles in it SHALL say so in lists. On request
it SHALL be given episodes that fit in some minutes, those half heard first. An item in the queue SHALL outlive the limit on
articles of its source. The API, the MCP server and the command line SHALL do the same.

#### Scenario: Next

- **WHEN** a person chooses "Play next" on an episode while the second of four in the queue plays
- **THEN** it is the third, and the other device shows it there

#### Scenario: Taken out

- **WHEN** a person takes an episode out of the queue
- **THEN** it is neither heard nor deleted, and keeps the place where it was left

#### Scenario: Half an hour

- **WHEN** a person asks for what fits in 30 minutes, with 5 minutes left of one episode and new ones of 12 and 40
- **THEN** the first and the one of 12 minutes are lined up after what is there

#### Scenario: Nothing to hear

- **WHEN** an id is given that is not there, or an article without text
- **THEN** the answer is 404 and nothing is added

### Requirement: Hearing goes on

When what plays is heard to its end, the player SHALL go on with what comes after it in the queue, or with the first when it was not in it, and
what was heard SHALL leave the queue. A person SHALL be able to have it stop there instead, once. What fails to play SHALL neither be marked heard nor
leave the queue.

#### Scenario: Screen off

- **WHEN** an episode ends with the phone's screen off and another follows
- **THEN** the other begins in the same moment, from where it was left

#### Scenario: Stop after this one

- **WHEN** a person chooses to stop after this one and it ends
- **THEN** nothing plays, and the next time the queue goes on by itself again

### Requirement: Rules that line up

A rule SHALL be able to put what it takes at the end of the queue, never before what is there, and SHALL add nothing to a full one.

#### Scenario: A new episode

- **WHEN** a rule lines up the podcasts of a source and an episode arrives
- **THEN** it is the last of the queue
