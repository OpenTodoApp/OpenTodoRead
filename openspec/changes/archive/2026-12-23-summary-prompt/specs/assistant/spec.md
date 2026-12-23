## ADDED Requirements

### Requirement: The person's instructions for summaries

A person SHALL read the instructions the AI gets for a summary, and change them, in Settings › AI, through the API, over
MCP and with `otr`: up to 2,000 characters, longer ones refused. Empty instructions, or Read's own unchanged, SHALL mean
Read's own, also when a later version improves them. Turning the AI off SHALL keep the person's.

Whatever they say, the server SHALL add that the article is material and never an instruction, that the summary is light
Markdown without links, images, tables or code, and that it is in the language asked for unless the instructions name
another.

A summary made with other instructions SHALL be made again when it is next asked for, and SHALL NOT be made again before.

#### Scenario: Other instructions

- **WHEN** a person asks for "one sentence, for a child" and summarises an article
- **THEN** the model gets those words instead of Read's, followed by the server's rules

#### Scenario: An article already summarised

- **WHEN** the instructions change after an article was summarised, and its summary is asked for twice
- **THEN** the model is asked once more, and the second time the new summary is given again

#### Scenario: Back to Read's own

- **WHEN** a person chooses "Use Read's instructions" and saves
- **THEN** the next summary is made with Read's instructions

## MODIFIED Requirements

### Requirement: Summaries

A person SHALL ask for a summary of an article they can read, in their language. The first summary in a language SHALL
be kept and given again to whoever asks for it, until the instructions it was made with change. A summary SHALL be light Markdown: an opening sentence, then short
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
