## MODIFIED Requirements

### Requirement: Today begins and ends

Today SHALL be a page and not a list: the date and a greeting, the first article still to read large, with its picture
when it has one, its first words and the way in, the others of the five small, and an end that says so. It SHALL show no
count of what is unread and no progress. At its end it SHALL offer five more when there are any, the rest, and why
these. The next article still to read SHALL be the
large one, and what was read SHALL go under the end, in rows as the library's, with why these were chosen. Once nothing is left to read the
end SHALL be the title of the page in place of the greeting, with five more as the first thing to press. On a day
with fewer than five, Today SHALL go on with what the person has under To read, as many as are missing, under its own name, and never with what is kept. The words of
a sponsor at the start of an article SHALL not be shown as its first words. The API, MCP and `otr` SHALL give what waits too.

#### Scenario: Opening Read

- **WHEN** a person opens Read with five articles chosen
- **THEN** they see a greeting, one article large and four small, and "That's all for today." after them

#### Scenario: Back from an article

- **WHEN** a person reads the large article and goes back
- **THEN** the next one still to read is the large one, and the one read is under the end, marked read

#### Scenario: A day that brought little

- **WHEN** one article is chosen for today and the person has two under To read
- **THEN** the chosen one is large, the two are under "To read", and the end comes after them

#### Scenario: Nothing left

- **WHEN** the person has read all of today's articles and has nothing under To read
- **THEN** "That's all for today." is the title, then what comes next, then what was read today

#### Scenario: A picture that does not come

- **WHEN** the picture of an article cannot be loaded
- **THEN** the article is shown with its words alone
