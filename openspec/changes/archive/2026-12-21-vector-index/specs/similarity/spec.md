## ADDED Requirements

### Requirement: Search stays fast with many articles

Vectors SHALL be searched through one index interface (put, remove, get, search), so that another index can take the
place of the one built in. The built-in index SHALL compare a question with every vector while there are few, using
every core, and SHALL build a navigable graph in the background once there are many, searching it as soon as it is
built and exactly until then. The graph SHALL be saved in the data folder and used again at the next start when it
still fits the vectors in the store, and built again otherwise. Search by graph SHALL reach the same floors of the
retrieval evaluation as the exact scan.

#### Scenario: A year of many sources

- **WHEN** a server holds vectors of 200,000 articles
- **THEN** a question is answered by the graph in a few milliseconds, finding at least nine in ten of the ten the exact scan would find

#### Scenario: A restart

- **WHEN** the server starts again with the graph it saved
- **THEN** it searches by graph at once, without building it again

#### Scenario: The graph is of other vectors

- **WHEN** the saved graph does not fit the vectors in the store
- **THEN** it is ignored, the graph is built again in the background, and searches scan every vector meanwhile
