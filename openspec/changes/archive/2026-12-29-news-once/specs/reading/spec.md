## ADDED Requirements

### Requirement: Each piece of news once in a list

A list SHALL show one row for the articles of a story, when more than one source wrote them: the first in the order of the
list, with the others as its versions. The row SHALL say beside its source how many other sources there are, and pressing that
SHALL open them under its title, one line each with source, title and time, which open the article. An article the person
did something with SHALL keep its own row. A list of what is unread, and the counts of what is unread, SHALL leave out an
article they did nothing with while they did something with another of its story; what a rule did, or marking a whole list
read, SHALL NOT count as such. Marking the rows of a list read SHALL mark their versions too. Today's five SHALL NOT have the
same news twice, nor bring back news that was refused. The person SHALL be able to turn this off, and every article then has its
own row.

#### Scenario: Three sources, one row

- **WHEN** three sources a person follows publish the same news
- **THEN** the list has one row for it that says "+2 sources", and pressing that shows the other two under it

#### Scenario: Read once

- **WHEN** a person reads the article of one of the three
- **THEN** the other two are not among the unread, and no source counts them

#### Scenario: Taken back

- **WHEN** a person skips the row and undoes it
- **THEN** the news is among the unread again

#### Scenario: Every article

- **WHEN** a person turns off "Show each piece of news once"
- **THEN** the three articles have a row each, and each says that other sources write about it
