## MODIFIED Requirements

### Requirement: Stories

Two articles of different sources published within 48 hours SHALL be on the same news when their texts are close and their
titles share at least three telling words, weighed by how much each says, or when their texts are all but the same. An
article SHALL join the story of the article it is closest to, when it is on the same news as at least half of that story,
or start a story with it. An article SHALL stay in the story it joined. A story SHALL span at most 72 hours: an article SHALL
NOT join a story when that would put its articles more than 72 hours apart. No AI SHALL be asked.

#### Scenario: The same news twice

- **WHEN** two sources publish the same news on the same day, in other words
- **THEN** both articles are in one story

#### Scenario: One subject, two pieces of news

- **WHEN** two sources publish advice on the same subject, with other titles
- **THEN** they are not put in a story together

#### Scenario: One source

- **WHEN** a single source publishes two similar articles
- **THEN** they are not put in a story together

#### Scenario: News that goes on

- **WHEN** an article each day is closest to the one of the day before, for six days
- **THEN** the first three days are one story, and the later days start another
