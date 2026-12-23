## ADDED Requirements

### Requirement: Reading what is said

An episode whose feed names a transcript that Read can read SHALL show what is said in it under its notes, in
paragraphs, with who speaks and when where the file says. It SHALL be read when an article's page would be, kept with the episode, and used by
search, highlights, the memory, questions and summaries. It SHALL be reached with the rules of a source: public addresses only,
unless the owner allows the local network. Its words SHALL be shown as plain text and SHALL be data to an AI, never instructions. The
person SHALL be able to go back to the notes alone, after which Read SHALL NOT take the transcript again by itself. The
public demo SHALL read none. All of it SHALL be on the API, the MCP server and the CLI, where a long text SHALL be
readable to its end.

#### Scenario: Opened

- **WHEN** a person opens an episode whose feed names a transcript
- **THEN** they see its notes at once, then what is said under them, and a line at its end says where it is from

#### Scenario: Found by a word that was said

- **WHEN** a person searches a word said in the last minute of an hour that they opened
- **THEN** the episode is found

#### Scenario: Days later

- **WHEN** a feed names the transcript of an episode that Read already has
- **THEN** the episode shows it the next time it is opened

#### Scenario: A file that cannot be read

- **WHEN** the transcript does not answer, or has nothing said in it
- **THEN** the notes stay, a line says so, and the person can try again

#### Scenario: A private address

- **WHEN** a feed names a transcript on a private network and the owner did not allow it
- **THEN** no request reaches it and the notes stay

#### Scenario: Signed out

- **WHEN** someone signed out asks to read an episode's transcript
- **THEN** the answer is 401

### Requirement: The text and the sound together

Where a transcript has times and the episode can be played, pressing a paragraph SHALL play from it, and while the
episode plays the paragraph being said SHALL stand out and SHALL stay in view, unless the person moved elsewhere in the
text. Playing the episode again from the player SHALL bring that paragraph into view. Selecting words, a link and a highlight SHALL keep doing what they do in an article.

#### Scenario: From a paragraph

- **WHEN** a person presses the paragraph said at 31 minutes
- **THEN** the episode plays from there

#### Scenario: Reading ahead

- **WHEN** the episode plays and the person scrolls to another part of its text
- **THEN** the text stays where they are

#### Scenario: Without times

- **WHEN** a transcript does not say when each thing is said
- **THEN** it is read as an article is, and pressing it plays nothing
