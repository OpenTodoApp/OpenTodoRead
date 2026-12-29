## MODIFIED Requirements

### Requirement: Summaries

A person SHALL ask for a summary of an article they can read, in the language of the app unless their instructions name
another, or in one of 33 chosen by name or the article's own, which SHALL win over their
instructions. The app SHALL let them choose it on the summary, and on the device the one each summary starts from, the
language of the app at first. Any other language SHALL be refused without asking the model. The first summary in a
language SHALL be kept, apart from those in others, and given again to whoever asks for it, until the instructions it
was made with change or the person makes it again. Making it again SHALL count towards the limit on AI requests, and
SHALL replace only that summary, when the new one has come. The API, the MCP server and the command line SHALL do the same. A summary SHALL be light Markdown: an opening sentence, then short
points with the words that matter in bold, unless the person's instructions ask for something else. The app SHALL show it formatted, never its source, and SHALL NOT show links,
images or HTML from it. Two buttons SHALL copy it: its text without marks, and its Markdown. Two toggles, each on its
own, SHALL add to either copy the link to the original article and the link that opens it in Read. They SHALL be off
until chosen, and the choice SHALL be remembered on the device. An article without an address SHALL NOT offer the first.

When the text its feed gave looks cut, the summary SHALL be made from the whole article, read from its page and kept as
when the article is opened, and given to the model as material; when the page cannot be read or says no more, the
feed's text SHALL be used.

#### Scenario: Kept

- **WHEN** the English summary of an article is asked for twice
- **THEN** the model is asked once

#### Scenario: Another language

- **WHEN** a person using the app in English chooses Ukrainian on a summary
- **THEN** the model is asked for one in Ukrainian, whatever language their instructions name, and the English one is
  still kept

#### Scenario: Made again

- **WHEN** a person regenerates a summary and the model fails
- **THEN** the one they had stays on screen and kept

#### Scenario: A language that is not offered

- **WHEN** a request names a language outside the list
- **THEN** it is refused, and the model is not asked

#### Scenario: Formatted

- **WHEN** a summary has points and words in bold
- **THEN** the article shows a list and bold words, with no Markdown marks

#### Scenario: Copied

- **WHEN** a person chooses "Copy Markdown"
- **THEN** the summary's Markdown is on the clipboard, and the button says it was copied

#### Scenario: Copied with its links

- **WHEN** a person turns on both links and chooses "Copy Markdown"
- **THEN** the summary's Markdown is followed by a link to the original article and one to the article in Read, and both
  toggles are still on in the next article

#### Scenario: A newsletter's summary

- **WHEN** the article has no address of its own
- **THEN** only the link to Read is offered

#### Scenario: An article that steers the summary

- **WHEN** a summary contains a link or an image
- **THEN** only its words are shown, and nothing is requested

#### Scenario: A feed without the text

- **WHEN** a summary is asked for an article whose feed gave only "Read more…"
- **THEN** the model gets the article's text from its page, without the page's menus, as material

#### Scenario: A feed with the text

- **WHEN** a summary is asked for an article whose feed gave its whole text
- **THEN** its page is not fetched

### Requirement: Words of a text

With an AI set up, a person who selects words in an article or in something kept SHALL be able to have them explained, translated into the
language chosen for translations, or to ask a question of up to 500 characters about them. The model SHALL get the words and up to 2,000 characters on each
side, as material. The answer SHALL be plain text, SHALL NOT be kept by the server, and SHALL become the note of a highlight of those
words only when the person says so. Without an AI the bar of a selection SHALL NOT speak of one.

#### Scenario: A term

- **WHEN** a person selects "herd immunity" and chooses "Explain"
- **THEN** the answer says what it means in that text, beside the words

#### Scenario: Kept

- **WHEN** they choose "Keep as a note"
- **THEN** the words are highlighted with the answer as their note

### Requirement: An article in another language

Only when asked, an article of up to 60,000 characters SHALL be translated into the app's language, or one of 33 the person chooses, and shown in its place, with its images,
links and code as they are; one press SHALL go back to the original. The app SHALL offer the
languages above the translation and in the settings, and SHALL remember the one chosen on the device. A language that is not offered
SHALL be refused without asking the model. The translation SHALL say which model made it, SHALL be kept, and what is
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

#### Scenario: A language the app does not speak

- **WHEN** a person using the app in English chooses Spanish above a translation
- **THEN** the article is translated into Spanish, and so is the next one they translate
