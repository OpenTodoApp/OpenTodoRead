# similarity Specification

## Purpose
Similar articles and vectors, without a model or with an embedding model the owner configures.

## Requirements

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

### Requirement: Questions find their material by meaning

A question SHALL find its articles by words and by vector together, compared with each article as a whole and with
each of its passages, in any language the model knows. A match by vector alone SHALL stand out from the question's
similarity to texts on nothing in particular.

#### Scenario: Other words

- **WHEN** a question uses words no article has, and an article's vector is close to the question's
- **THEN** that article is given to the model

#### Scenario: Another language

- **WHEN** a question in Italian is about what an English article says
- **THEN** that article is found

#### Scenario: Deep in a long article

- **WHEN** what a question asks is only in a late paragraph of a long article
- **THEN** that article is found by that passage

### Requirement: Similar articles for agents

Agents SHALL list the articles similar to one with the `similar_articles` tool.

#### Scenario: An agent asks

- **WHEN** an agent calls `similar_articles` with an article's id
- **THEN** it gets the same articles the app lists

### Requirement: Choosing the search model

The owner SHALL choose for the server what makes the vectors: the built-in model, an external embedding model (an
address, a model and a key, which can be tried before saving), or words. The choice SHALL be on the API, MCP and the
CLI; a token SHALL be able to choose only the built-in model or words. The external model's key SHALL be kept in the
secrets file, never in the database, and shown to nobody. An embedding model set up with the AI before the choice
existed SHALL be kept as the external model.

#### Scenario: An agent tries to send articles elsewhere

- **WHEN** an agent with a token sets an external model
- **THEN** it is refused, and the model in use does not change

#### Scenario: An external model

- **WHEN** the owner sets Ollama's address and embeddinggemma and saves
- **THEN** every vector is redone by it in the background

### Requirement: Search quality is measured

The server's tests SHALL measure search on a set of articles and questions kept in the repository, including
questions in another language, questions answered deep in long articles and questions with no answer, and SHALL fail
when a measure falls below its floor.

#### Scenario: A change makes search worse

- **WHEN** a change lowers recall in the first five below its floor
- **THEN** the server's tests fail

### Requirement: Search stays fast with many articles

Vectors SHALL be searched through one index interface (put, remove, get, compare, search), so that another index can
take the place of the one built in. The built-in index SHALL fit a server with 1 GB of memory: it SHALL keep in memory
only what finds candidates (the vector of each whole text at 4 bits a dimension, and one bit a dimension of every
vector), and SHALL decide among the candidates with the exact vectors read from the store. It SHALL search the whole
texts by a navigable graph built in the background once there are many, exactly until then and below. The graph SHALL
be saved in the data folder and used again at the next start when it still fits the vectors in the store, and built
again otherwise. Search SHALL reach the same floors of the retrieval evaluation with and without the graph.

#### Scenario: A year of many sources

- **WHEN** a server holds vectors of 200,000 articles of 8 vectors each
- **THEN** the index takes at most 150 MB of memory, and a question finds at least nine in ten of the ten the exact search would find

#### Scenario: A restart

- **WHEN** the server starts again with the graph it saved
- **THEN** it searches by graph at once, without building it again

#### Scenario: The graph is of other vectors

- **WHEN** the saved graph does not fit the vectors in the store
- **THEN** it is ignored, the graph is built again in the background, and searches scan every whole text meanwhile

### Requirement: The embedding model is found from the AI settings

Settings › AI SHALL say which embedding model is in use and lead to the page where it is chosen, also when no AI is
set up.

#### Scenario: Looking for it under AI

- **WHEN** a person opens Settings › AI
- **THEN** they read the embedding model in use, and one click opens its choice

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
