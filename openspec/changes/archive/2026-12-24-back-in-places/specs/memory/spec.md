## ADDED Requirements

### Requirement: Going back in the memory

Each page of the memory SHALL have its address under `/memory`: the first page, a category, something kept and a subject
asked about. Back, in the browser or on a phone, SHALL go one step at a time: from something kept to where it was opened,
from a list to the first page. Changing category in the list, or opening another kept thing beside it, SHALL not add a
step. What was searched on the first page SHALL still be there after opening something found.

#### Scenario: Back from a list

- **WHEN** a person opens a shelf, chooses another category and goes back in the browser
- **THEN** they are on the memory's first page

#### Scenario: Back from something kept

- **WHEN** a person opens something kept from a list and goes back
- **THEN** the list is there, and going back again gives the first page

#### Scenario: A reload

- **WHEN** a person reloads the page on a category
- **THEN** the same category is shown
