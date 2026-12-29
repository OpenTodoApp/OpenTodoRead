## MODIFIED Requirements

### Requirement: Finding

The memory SHALL list newest first, a page at a time, each kept thing with its first highlight and how many highlights
and notes it has. Its row SHALL look as one of the library, with a lit bookmark that opens its note, its category and the way out
of the memory. A search SHALL list what speaks of it best first, found by words in titles, texts, highlights and
notes and by meaning, in any language the search model knows, and SHALL list nothing when nothing stands out. Exact
words in quotes, words left out with a dash, `title:`, `author:` and `source:`, and the filters `site:`, `minutes:`, `before:` and `after:`, by the day it was kept, SHALL work as in the lists and always
hold; meaning SHALL stand in only for the other words. A category SHALL list itself and what is below it; "-" SHALL list what is not placed.

#### Scenario: Found by a note

- **WHEN** a person searches a word that is only in a note beside a highlight
- **THEN** the kept thing is listed

#### Scenario: Found by meaning

- **WHEN** a person searches "un database in un solo file" and kept an English article on SQLite
- **THEN** that article is listed first

#### Scenario: Nothing about it

- **WHEN** a person searches a subject nothing kept speaks of
- **THEN** nothing is listed

#### Scenario: By meaning, but not that

- **WHEN** a person searches "un database in un solo file -title:sqlite" and kept only an article titled "Why SQLite is enough"
- **THEN** nothing is listed

