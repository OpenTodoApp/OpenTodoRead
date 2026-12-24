## ADDED Requirements

### Requirement: A video with its words

The page of a YouTube video SHALL be one article however its address is written, that of a followed channel included. What is said in it
SHALL be taken only from who saves it: Read SHALL NOT ask YouTube for it. With it, the article SHALL have what is said with its times, under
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

An article that is the page of a video SHALL show its still picture, through this server. Its player SHALL be loaded from YouTube only when
the person presses it, or a paragraph with a time, and SHALL then play from there and stay in view until closed.

#### Scenario: Only reading

- **WHEN** a person reads the transcript of a video and presses nothing
- **THEN** their browser sends nothing to YouTube

#### Scenario: From a paragraph

- **WHEN** they press a paragraph said at 1:15
- **THEN** the video plays from there
