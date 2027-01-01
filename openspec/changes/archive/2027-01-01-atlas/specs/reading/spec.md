## ADDED Requirements

### Requirement: Quiet names in an article

In an article the first mention of a name that other articles or kept things have too SHALL carry a faint dotted line and lead
to its page when touched; nothing else of the text SHALL change, no more than eight SHALL be marked, only those known to be a person, an organisation or a place, and words inside a link or a
highlight SHALL not be. The same names SHALL be at the end of the article, for the keyboard. The menu of the text's look
SHALL turn the lines off, on that device.

#### Scenario: A name that leads somewhere

- **WHEN** an article names Sam Altman three times and five other articles do too
- **THEN** the first mention has the line, and touching it opens his page

#### Scenario: A name met only here

- **WHEN** no other article and nothing kept has the name
- **THEN** it has no line and is not at the end of the article

#### Scenario: Turned off

- **WHEN** the person turns the lines off
- **THEN** no article has them, and the names stay at its end
