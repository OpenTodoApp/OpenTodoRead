## ADDED Requirements

### Requirement: What fits in the time one has

A person SHALL say how many minutes they have, from 5 to 180, and whether to read, to listen or both, and SHALL be shown at once what fits: articles and episodes whose minutes
together are no more than that, the ones begun and those put off or lined up before what is new, at most one new one from a source. What was put off until later than now,
read or muted SHALL not be there. Listening SHALL count the speed the person hears at, and SHALL have articles only where the device has a voice. With both, reading SHALL
come first and listening after it. One long episode, or a text already begun, MAY be there for a part of it, which SHALL be said. The person SHALL change a piece for
another or take it out before beginning. It SHALL need no AI and change nothing. The API, the MCP server and the command line SHALL answer the same. On the public demo there SHALL be no episodes in it.
Its page SHALL be one press away from any page on a computer, beside the search, and in the library on a phone; Today and the phone's bar SHALL not change for it. There
SHALL be few pieces for the time: two, and one more for every ten minutes.

#### Scenario: A quarter of an hour

- **WHEN** a person with an article left at 6 minutes from its end, and new ones of 4, 9 and 30 minutes, asks for 15 minutes to read
- **THEN** the first is the one begun, the others fit in what is left, and the one of 30 minutes is not there

#### Scenario: Only long episodes

- **WHEN** a person asks for 20 minutes to listen and the only episode is of an hour, left at its tenth minute
- **THEN** they are given 20 minutes of it, from the tenth

#### Scenario: Faster

- **WHEN** a person who hears at 1.5 asks for 20 minutes to listen
- **THEN** an episode of 30 minutes fits whole

#### Scenario: Another

- **WHEN** a person asks for another in place of a piece
- **THEN** one of the same kind that fits takes its place, and the others stay

#### Scenario: Nothing fits

- **WHEN** there is nothing to read or to hear that fits
- **THEN** the page says so, and there is nothing to begin

#### Scenario: Not a time

- **WHEN** the API is asked for 3 minutes, or for a kind it does not know
- **THEN** it answers 400

#### Scenario: Signed out

- **WHEN** someone signed out asks what fits
- **THEN** the answer is 401

### Requirement: Going through it, to its end

Begun, each piece SHALL lead to the next without a list between them: at the end of an article the next is offered as the next article is, and what is heard
goes on by itself to what is heard after it, before anything in the queue. A line SHALL show the pieces, each as long as it takes, filled by what was read and heard and not by the time that
passes. There SHALL be no countdown and no alarm. A part of an episode SHALL stop where the time ends, and go on from there the next time. After the last piece an end SHALL say that it is over
and list what was there, with what can be decided about each; nothing more SHALL begin by itself. The person SHALL stop or skip a piece at any moment, which SHALL mark nothing read; going on from the end of an article SHALL mark it read where an end
does, also one put off. A sitting left SHALL be
there to go on with on that device until the next day, and SHALL not be counted or remembered after.

#### Scenario: From one article to the next

- **WHEN** a person reaches the end of the first article of a sitting and goes on
- **THEN** the second opens, and the line shows the first one full

#### Scenario: From reading to listening

- **WHEN** the next piece after an article is an episode
- **THEN** going on plays it, with the whole player in view

#### Scenario: One after the other

- **WHEN** an episode of a sitting ends with the screen off, the next piece is an episode too, and there are others in the queue
- **THEN** the next piece plays in the same moment, and after the last one nothing does

#### Scenario: The end of a part

- **WHEN** 20 minutes of an episode of an hour were heard
- **THEN** it stops, the end is shown, and the episode is half heard at that point

#### Scenario: Left and come back

- **WHEN** a person closes Read in the second piece and opens the page again that evening
- **THEN** it offers to go on from the second piece
