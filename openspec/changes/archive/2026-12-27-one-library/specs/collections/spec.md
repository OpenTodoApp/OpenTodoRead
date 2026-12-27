## ADDED Requirements

### Requirement: A collection with an order

A collection MAY have an order of its own, in which it SHALL be listed unless another order is asked for; a new article
SHALL come last. What a person carried as a route SHALL be such a collection, with the route's name and its articles in
the same order, and what they wrote along it SHALL be in the notes of its articles. A name MAY have up to 200 characters.

#### Scenario: What was a route

- **WHEN** a server with a route of three articles and a thought after the second is updated
- **THEN** there is a collection with the route's name and the three in the same order, and the thought is in the note of the second

#### Scenario: Only thoughts

- **WHEN** a route held thoughts and no article
- **THEN** they are a page of the memory under the route's name

#### Scenario: One more

- **WHEN** a person puts another article in that collection
- **THEN** it comes last
