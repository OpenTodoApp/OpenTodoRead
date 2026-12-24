## MODIFIED Requirements

### Requirement: Highlights given back

Today SHALL show one of the person's highlights, with its note, when it was made and what it is from, a way to read that
again and a way to go back over a few. The highlights offered SHALL be the same all day and others the next, those older than a week
first. The API, MCP and `otr` SHALL give them too, of one category when asked. With no highlight Today SHALL show nothing in their place.

#### Scenario: An old highlight

- **WHEN** a person who highlighted a sentence in March opens Read in December
- **THEN** that sentence may be on Today, with "You highlighted it in March" and the title it is from

#### Scenario: Too many asked for

- **WHEN** a script asks for a hundred highlights at once
- **THEN** the answer is 400

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for the highlights of the day
- **THEN** the answer is 401

## ADDED Requirements

### Requirement: Going back over highlights

From Today, the memory and a category a person SHALL be able to go back over up to five highlights, one at a time, and say of
each whether it comes back soon, in a while or never. Soon SHALL be a week; in a while a month, then twice as long each time up
to a year; never SHALL keep the highlight in the memory. A sitting SHALL have an end and SHALL NOT say how many wait, how many days
were missed or in how many it was done. The API, MCP and `otr` SHALL do the same.

#### Scenario: In a while, twice

- **WHEN** a person answers "In a while" to a highlight, and again when it comes back
- **THEN** it rests thirty days the first time and sixty the second

#### Scenario: Not again

- **WHEN** a person answers "Not again"
- **THEN** the highlight is never given back, and is still in its article, in search and in the export

#### Scenario: Weeks away

- **WHEN** a person comes back after a month
- **THEN** they are offered a few highlights as on any day, and nothing says that others are late

### Requirement: Being asked before a highlight is shown

A person SHALL be able to hide words of a highlight, or write a question for it, and Read SHALL then show it covered, or the
question alone, until they ask to see it. A screen reader SHALL hear that words are hidden and SHALL NOT be told them. Those due
SHALL come first, up to half of what is given back. Today and the first page of the memory SHALL NOT show them uncovered.

#### Scenario: Hidden words

- **WHEN** a person hides "change" in a highlight and it comes back in a sitting
- **THEN** its place is seen, the word is not, and one press shows it

#### Scenario: A word that is not there

- **WHEN** a script hides the ninetieth word of a highlight of ten
- **THEN** the answer is 400 and nothing changes
