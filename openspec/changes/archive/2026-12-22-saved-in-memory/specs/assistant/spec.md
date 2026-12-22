## MODIFIED Requirements

### Requirement: Questions with sources

A person SHALL ask a question of up to 500 characters about what they follow. The server SHALL find the articles
without a model, among those the person follows or kept, send them to the model numbered, and answer with the text
and the articles it cites.

#### Scenario: An answer with its source

- **WHEN** a person asks "Why is SQLite enough?" and follows an article about it
- **THEN** the answer cites it as [1] and the article is listed as source 1

#### Scenario: Nothing to read

- **WHEN** no article matches the question's words
- **THEN** the answer is 422 and no model is asked
