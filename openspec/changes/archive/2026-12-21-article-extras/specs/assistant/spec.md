## MODIFIED Requirements

### Requirement: Summaries

A person SHALL ask for a summary of an article they can read, in their language. The first summary in a language SHALL
be kept and given again to whoever asks for it. A summary SHALL be light Markdown: an opening sentence, then short
points with the words that matter in bold. The app SHALL show it formatted, never its source, and SHALL NOT show links,
images or HTML from it. Two buttons SHALL copy it: its text without marks, and its Markdown.

#### Scenario: Kept

- **WHEN** the English summary of an article is asked for twice
- **THEN** the model is asked once

#### Scenario: Formatted

- **WHEN** a summary has points and words in bold
- **THEN** the article shows a list and bold words, with no Markdown marks

#### Scenario: Copied

- **WHEN** a person chooses "Copy Markdown"
- **THEN** the summary's Markdown is on the clipboard, and the button says it was copied

#### Scenario: An article that steers the summary

- **WHEN** a summary contains a link or an image
- **THEN** only its words are shown, and nothing is requested
