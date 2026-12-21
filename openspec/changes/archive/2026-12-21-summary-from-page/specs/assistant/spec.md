## MODIFIED Requirements

### Requirement: Summaries

A person SHALL ask for a summary of an article they can read, in their language. The first summary in a language SHALL
be kept and given again to whoever asks for it. When the text its feed gave is missing or only a few lines, the summary
SHALL be made from the article's page at its link, read with the same rules as a source and given to the model as
material; when the page cannot be read or says less, the feed's text SHALL be used.

#### Scenario: Kept

- **WHEN** the English summary of an article is asked for twice
- **THEN** the model is asked once

#### Scenario: A feed without the text

- **WHEN** a summary is asked for an article whose feed gave only "Read more…"
- **THEN** the model gets the article's text from its page, without the page's menus, as material

#### Scenario: A feed with the text

- **WHEN** a summary is asked for an article whose feed gave its whole text
- **THEN** its page is not fetched
