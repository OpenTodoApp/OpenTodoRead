## ADDED Requirements

### Requirement: Words of a text

With an AI set up, a person who selects words in an article or in something kept SHALL be able to have them explained, translated into the
app's language, or to ask a question of up to 500 characters about them. The model SHALL get the words and up to 2,000 characters on each
side, as material. The answer SHALL be plain text, SHALL NOT be kept by the server, and SHALL become the note of a highlight of those
words only when the person says so. Without an AI the bar of a selection SHALL NOT speak of one.

#### Scenario: A term

- **WHEN** a person selects "herd immunity" and chooses "Explain"
- **THEN** the answer says what it means in that text, beside the words

#### Scenario: Kept

- **WHEN** they choose "Keep as a note"
- **THEN** the words are highlighted with the answer as their note

### Requirement: An article in another language

Only when asked, an article of up to 60,000 characters SHALL be translated into the app's language and shown in its place, with its images,
links and code as they are; one press SHALL go back to the original. The translation SHALL say which model made it, SHALL be kept, and what is
translated SHALL NOT be asked of the model again, also when the person stops in the middle. It SHALL NOT add a link, an image or any element
with attributes that the article does not have. Highlights and the reading place SHALL stay those of the original.

#### Scenario: Asked twice

- **WHEN** a translated article is translated again
- **THEN** the model is not asked

#### Scenario: A text that steers the translator

- **WHEN** the model answers with a link to another address
- **THEN** only its words are shown

#### Scenario: A book

- **WHEN** the text is longer
- **THEN** the answer says to select a passage, and the model is not asked
