## MODIFIED Requirements

### Requirement: Reading articles for entities

When the owner has configured a model and turned tagging on, the server SHALL read new articles of the sources followed
for the people, organisations, places and topics they are about, each article once. A person, organisation or place
SHALL be kept only when its name is written in the article. With tagging off or no model, no article SHALL be sent.

#### Scenario: Tagging off

- **WHEN** a model is configured and tagging is off
- **THEN** no article is sent to the model

#### Scenario: A made-up name

- **WHEN** the model names a person the article does not name
- **THEN** the article is not said to be about that person
