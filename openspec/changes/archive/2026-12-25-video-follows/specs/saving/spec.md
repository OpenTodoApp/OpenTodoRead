## MODIFIED Requirements

### Requirement: The player of a video

An article that is the page of a video SHALL show its still picture, through this server. Its player SHALL be loaded from YouTube only when
the person presses it, or a paragraph with a time, and SHALL then play from there and stay in view until closed.
While it plays the paragraph being said SHALL stand out and SHALL stay in view under the player, unless the person moved elsewhere in the
article. The app SHALL run no script of YouTube's for this, and SHALL take from the player only its time and whether it plays; when the
player does not say them, the rest SHALL work the same.

#### Scenario: Only reading

- **WHEN** a person reads the transcript of a video and presses nothing
- **THEN** their browser sends nothing to YouTube

#### Scenario: From a paragraph

- **WHEN** they press a paragraph said at 1:15
- **THEN** the video plays from there

#### Scenario: Reading along

- **WHEN** the video goes from what is said at 1:15 to what is said at 1:30
- **THEN** the paragraph of 1:30 stands out, and comes into view if they were at the one before

#### Scenario: Reading something else

- **WHEN** they scrolled away from what is being said
- **THEN** the page stays where they are

#### Scenario: The same paragraph again

- **WHEN** they press the paragraph they had pressed before
- **THEN** the video goes back to it
