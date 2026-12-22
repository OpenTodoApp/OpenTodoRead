## MODIFIED Requirements

### Requirement: Vectors without a paid key

The server SHALL give vectors to every article someone follows of the last year, to every kept article and to
everything in the memory, of the whole text and of each passage of a long one. By default the multilingual model built into
the server SHALL make them, sending nothing anywhere and needing nothing installed. The owner SHALL be able to choose
instead an external embedding model or the words alone; vectors of a model other than the current one SHALL be
redone in the background, and how many are done SHALL be said.

#### Scenario: No model

- **WHEN** no AI and no external model are configured
- **THEN** articles get vectors of the built-in model, and no request leaves the server

#### Scenario: A new model

- **WHEN** the owner changes the search model
- **THEN** the vectors of the old model are redone with the new one, and the search settings say how many are done

### Requirement: Similar articles

An article SHALL list up to five articles of the last year similar to it that the person can read, most similar
first, leaving out the article itself and those below the embedder's threshold.

#### Scenario: Two articles on the same news

- **WHEN** two sources a person follows publish the same news
- **THEN** each article lists the other as similar

#### Scenario: Not followed

- **WHEN** a similar article comes from a source the person does not follow and did not keep
- **THEN** it is not listed
