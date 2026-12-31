## ADDED Requirements

### Requirement: Finding an article among many

The library SHALL be narrowed by one source or one folder, by one collection and by date, each alone or together, in a part of it and in a
search; what it is narrowed to SHALL be in its address and in sight, and be taken away with one press. Any list by date, in the library or
not, SHALL go to a month: it offers the months it has articles of, in the person's own time, and then begins with that month and goes on
from there. There SHALL be one search of articles, in the library: a list SHALL lead to it, and it SHALL begin with the source, the folder
or the collection that list is of; going back SHALL be on the list. The API, MCP and `otr` SHALL give the months of a list and a list from
a month.

#### Scenario: An article of last March

- **WHEN** a person with 19,000 articles chooses a folder and March 2026 in the library
- **THEN** the list begins with the last article of that folder in March, and goes back from there

#### Scenario: Searching from a list

- **WHEN** a person looks at a source's list and searches from it
- **THEN** the search of the library opens on that source, which one press takes away, and Back is on the list

#### Scenario: The person's own calendar

- **WHEN** an article came out at 23:30 UTC on 30 November and the person is in Rome
- **THEN** it is among those of December

#### Scenario: Nothing with these filters

- **WHEN** nothing in a part of the library meets the filters
- **THEN** it says so, and that one can be taken away

#### Scenario: A month that is not one

- **WHEN** a script asks for a list from `month=2026-13`
- **THEN** the answer is 400

#### Scenario: Months, signed out

- **WHEN** someone who is not signed in asks for the months of a list
- **THEN** the answer is 401
