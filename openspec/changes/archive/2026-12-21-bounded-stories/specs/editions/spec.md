## MODIFIED Requirements

### Requirement: Stories

An article SHALL join the story of the most similar article from another source published within 48 hours, when
they say the same thing, or start a story with it. An article SHALL stay in the story it joined. A story SHALL span at
most 72 hours: an article SHALL NOT join a story when that would put its articles more than 72 hours apart.

#### Scenario: The same news twice

- **WHEN** two sources publish the same news on the same day
- **THEN** both articles are in one story

#### Scenario: One source

- **WHEN** a single source publishes two similar articles
- **THEN** they are not put in a story together

#### Scenario: News that goes on

- **WHEN** an article each day is closest to the one of the day before, for six days
- **THEN** the first three days are one story, and the later days start another
