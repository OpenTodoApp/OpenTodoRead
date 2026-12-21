## MODIFIED Requirements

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
