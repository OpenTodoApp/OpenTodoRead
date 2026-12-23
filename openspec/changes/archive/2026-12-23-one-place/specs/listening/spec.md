## ADDED Requirements

### Requirement: One place to read and to listen

In an episode whose text has times, where the person reads and where they listen SHALL be the same place, on every device: it
opens at the paragraph where they stopped listening, and hearing it goes on from the paragraph they read on to. Looking for
something in the text SHALL NOT move the place: it moves only ahead, and only as far as they read on. The headphones SHALL start the sound from
the paragraph at the top of the page. Read to its end, an episode SHALL be read, as one heard to its end. Where the text has no times,
Read SHALL say so, and the two places stay apart. In an article heard with the device's voice they are one place too.

#### Scenario: From listening to reading

- **WHEN** a person stops an episode at 31 minutes on a walk and opens it on the computer
- **THEN** the page is at the paragraph said at 31 minutes

#### Scenario: From reading to listening

- **WHEN** they read on to the paragraph said at 40 minutes, and press play on the phone
- **THEN** it plays from there

#### Scenario: Looking for something

- **WHEN** they jump to the first minute, or far ahead, and leave
- **THEN** the episode still goes on from where they were

#### Scenario: For scripts and agents

- **WHEN** `place` is set in an episode whose text has times
- **THEN** its `position` is the second of that paragraph, and the other way round

#### Scenario: Without times

- **WHEN** the text of an episode has no times
- **THEN** the line under it says that reading and listening each keep their own place
