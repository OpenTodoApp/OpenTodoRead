## ADDED Requirements

### Requirement: Similar articles stand apart from the article

The app SHALL show similar articles after the end of the article, in a band of their own with its title, on another
ground and in the type of the app, so that they are not read as part of the text. Without similar articles there SHALL
be no band.

#### Scenario: The end of an article

- **WHEN** a person reaches the end of an article that has similar ones
- **THEN** the text ends, and the band "Similar articles" follows, visibly outside it

#### Scenario: Nothing similar

- **WHEN** an article has no similar ones
- **THEN** nothing follows its end
