# similarity Specification

## Purpose
Similar articles and vectors, without a model or with an embedding model the owner configures.

## Requirements

### Requirement: Vectors without a paid key

The server SHALL give every article someone follows of the last 30 days a vector. Without a configured embedding
model it SHALL make the vector itself from the article's words, sending nothing anywhere; with one, the configured
model SHALL make it. Vectors of a model other than the current one SHALL be redone.

#### Scenario: No model

- **WHEN** no AI is configured
- **THEN** articles still get vectors, and no request leaves the server

#### Scenario: A new model

- **WHEN** the owner changes the embedding model
- **THEN** the vectors of the old model are redone with the new one

### Requirement: Similar articles

An article SHALL list up to five articles of the last 30 days similar to it that the person can read, most similar
first, leaving out the article itself and those below the embedder's threshold.

#### Scenario: Two articles on the same news

- **WHEN** two sources a person follows publish the same news
- **THEN** each article lists the other as similar

#### Scenario: Not followed

- **WHEN** a similar article comes from a source the person does not follow and did not save
- **THEN** it is not listed

### Requirement: Questions find their material by meaning

A question to the AI SHALL find its articles by words and by vector together.

#### Scenario: Other words

- **WHEN** a question uses words no article has, and an article's vector is close to the question's
- **THEN** that article is given to the model

### Requirement: Similar articles for agents

Agents SHALL list the articles similar to one with the `similar_articles` tool.

#### Scenario: An agent asks

- **WHEN** an agent calls `similar_articles` with an article's id
- **THEN** it gets the same articles the app lists
