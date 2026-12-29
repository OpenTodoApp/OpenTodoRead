## MODIFIED Requirements

### Requirement: A video with its words

The page of a YouTube video SHALL be one article however its address is written, that of a followed channel included. What is said in it
SHALL be taken only from who saves it, or from the file of their library in another app: Read SHALL NOT ask YouTube for it. With it, the article SHALL have what is said with its times, under
the text it came with, to read, search, highlight and translate like any other. Without it, a video by its address SHALL have its title,
channel and picture.

#### Scenario: From the browser

- **WHEN** a person saves the page of a video with the extension
- **THEN** the article under Later has its description and its transcript, and the transcript's panel in the page is as it was

#### Scenario: Of a followed channel

- **WHEN** the video saved is already an article of a channel
- **THEN** that article gets the transcript, and there is still one

#### Scenario: No transcript

- **WHEN** YouTube shows none for the video
- **THEN** the video is saved, and the extension says it has none

### Requirement: The player of a video

An article that is the page of a video, or a page of one kept in the memory, SHALL show its still picture, through this server. Its player SHALL be loaded from YouTube only when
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

#### Scenario: In the memory

- **WHEN** they open a video of the memory that is no article
- **THEN** its player is above its text, or above its link when it has no text, and plays the same way

#### Scenario: Reading along

- **WHEN** the video goes from what is said at 1:15 to what is said at 1:30
- **THEN** the paragraph of 1:30 stands out, and comes into view if they were at the one before

#### Scenario: Reading something else

- **WHEN** they scrolled away from what is being said
- **THEN** the page stays where they are

#### Scenario: The same paragraph again

- **WHEN** they press the paragraph they had pressed before
- **THEN** the video goes back to it
