## MODIFIED Requirements

### Requirement: Summaries

A person SHALL ask for a summary of an article they can read, in English, Italian, Ukrainian or the article's own language.
The app SHALL let the person choose a default on the device, initially the interface language, and change it for an individual article.
The first summary in a language SHALL be kept and given again to whoever asks for it, unless the person explicitly regenerates it.
Regeneration SHALL use the same AI rate limit and replace only that language's cached summary on success. A summary SHALL be light Markdown: an opening sentence, then short
points with the words that matter in bold. The app SHALL show it formatted, never its source, and SHALL NOT show links,
images or HTML from it. Two buttons SHALL copy it: its text without marks, and its Markdown. Two toggles, each on its
own, SHALL add to either copy the link to the original article and the link that opens it in Read. They SHALL be off
until chosen, and the choice SHALL be remembered on the device. An article without an address SHALL NOT offer the first.

When the text its feed gave looks cut, the summary SHALL be made from the whole article, read from its page and kept as
when the article is opened, and given to the model as material; when the page cannot be read or says no more, the
feed's text SHALL be used.

#### Scenario: Kept

- **WHEN** the English summary of an article is asked for twice
- **THEN** the model is asked once

#### Scenario: A different language

- **WHEN** a person chooses Ukrainian while using the English interface
- **THEN** the model is asked for a Ukrainian summary and it is kept separately from the English one

#### Scenario: Regenerated

- **WHEN** a person explicitly regenerates a summary
- **THEN** the model is asked again and the cached summary in that language is replaced only on success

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

