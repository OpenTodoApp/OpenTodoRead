## ADDED Requirements

### Requirement: Bringing in saved links

A signed-in person SHALL be able to bring into the memory the links they saved in Pocket or Omnivore, from the file either
gave them. Before anything is kept, they SHALL be able to see how many links it holds and how many are new. Each link SHALL
be kept with its title, the day it was saved, its tags and its highlights with their notes, in a category named after the app
and its first tag. A text in the file SHALL be kept, safe to show. A link that is in the memory already SHALL NOT be kept
twice and SHALL only get what it lacks.

The other texts SHALL be read from their pages in the background, to public addresses only, never many pages of one site at
once, and go on after a restart. The person SHALL see how many are left. A highlight SHALL be put in the text where its
words are; one whose words are not there SHALL go in the note. A page that cannot be read SHALL leave its title and link.

It SHALL be possible in the app, on the API and the CLI; an agent SHALL be able to bring in links it gives, from any app.
The demo SHALL bring in nothing.

#### Scenario: Seen first

- **WHEN** a person chooses the file Pocket gave them
- **THEN** they see how many links it has and how many are new, and nothing is kept until they say so

#### Scenario: A page that is still there

- **WHEN** a link from Pocket had a highlight and its page can be read
- **THEN** its text is in the memory with the highlight in it, at the day it was saved

#### Scenario: A page that is gone

- **WHEN** Omnivore's file has the text of a page that is gone
- **THEN** the text is in the memory, and its site is not asked

#### Scenario: Twice

- **WHEN** the same file is brought in again
- **THEN** nothing changes

#### Scenario: A busy site

- **WHEN** a site answers that there are too many requests
- **THEN** its other pages are left for an hour, and those of other sites are read

#### Scenario: Another file

- **WHEN** the file is neither Pocket's nor Omnivore's
- **THEN** the server answers 400 and nothing is kept

#### Scenario: Signed out

- **WHEN** someone signed out sends a file
- **THEN** the server answers 401
