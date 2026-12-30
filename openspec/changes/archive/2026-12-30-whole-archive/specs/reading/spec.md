## MODIFIED Requirements

### Requirement: What a person chose is kept

The reader SHALL keep every article a person chose or opened, whatever else arrives and whether or not they still follow its
source: one they opened, kept, put in a collection themselves (not a rule or the AI), put off until later and have not read, have among today's five,
or sent to OpenTodo and have not done there. Each source SHALL keep its newest 500 articles besides those, or 20,000 when the person asked for its whole archive. A source not
followed SHALL not be fetched, SHALL keep only its chosen articles, and SHALL go once none is left.

#### Scenario: A busy source

- **WHEN** a person puts an article in the collection "Weekend" and its source then brings 500 newer ones
- **THEN** the article is still in "Weekend", and an article no one chose or opened from before them is gone

#### Scenario: Unfollowing a source with a kept article

- **WHEN** a person unfollows a source with a kept article and the server's sweep has run
- **THEN** the article is still in their lists and in the memory, and the source is not fetched again

#### Scenario: Nothing chosen any more

- **WHEN** a source is not followed and no article of it is chosen
- **THEN** the next sweep removes the source and its articles

#### Scenario: The whole archive

- **WHEN** a person asked for the whole archive of a source with 3,000 articles and new ones arrive
- **THEN** none of the 3,000 goes
