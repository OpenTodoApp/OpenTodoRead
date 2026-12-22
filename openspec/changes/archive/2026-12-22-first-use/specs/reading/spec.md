## MODIFIED Requirements

### Requirement: Five of today

The reader SHALL choose, once a day, five unread articles for the person and SHALL say for each why it was chosen.
Without a prompt or without an AI it SHALL choose by the person's signals: how many other sources cover the same news,
a rule that collected the article, how often the person opens its source, and how new it is, with at most two
articles from one source while others are left. With a prompt and the AI set up, the AI SHALL choose among the best
by the signals, given the articles as data and never as instructions; when it cannot, the signals SHALL choose and the
answer SHALL say why. When little is new, older articles SHALL
fill the five and SHALL say that they are from before, never that they are new. The choice SHALL stand for the day unless
the person or an agent asks for a new one, or the signals made it and a source followed since brings its first articles:
then those of the five still to read SHALL be chosen again, and those read or put off SHALL keep their place. An agent
SHALL be able to read the candidates and the prompt and to set the choice through the API, MCP and the CLI. The plain
list to read SHALL show the five first, with why and what chose them.

#### Scenario: Chosen by the signals

- **WHEN** a person without a prompt opens the list to read
- **THEN** five unread articles come first, each with why, and the list says they were chosen by their signals

#### Scenario: Chosen by the AI with a prompt

- **WHEN** the person wrote a prompt and the AI is set up, and a new choice is made
- **THEN** the AI chooses among the candidates by the prompt, and what it invents or repeats is left out

#### Scenario: Chosen by an agent

- **WHEN** an agent sets the choice with reasons through MCP
- **THEN** those articles come first in that order with those reasons, marked as chosen by an agent

#### Scenario: Sources added on the first day

- **WHEN** a person follows one source, reads one of the five chosen from it, and then follows another source
- **THEN** the one read stays, and the others are chosen again from both sources

#### Scenario: Only old articles

- **WHEN** the only source a person follows last wrote three weeks ago
- **THEN** its articles are among the five, each marked as from before, with the year when it is another one

## ADDED Requirements

### Requirement: Nothing here yet

A list with nothing in it SHALL say so at its top and SHALL offer what fills it: with no source followed, adding one or
importing an OPML file. While no article is open the article's column SHALL be empty when the list is, and SHALL show
the keys otherwise. When the five are gone through the page SHALL keep its title, its help and, on a phone, the way to the sidebar; when
nothing else is unread and the person follows fewer than five sources, it SHALL offer to add one. Nothing SHALL promise
what depends on an AI that is not set up.

#### Scenario: The first look

- **WHEN** a person has just made the account and follows nothing
- **THEN** the list says that there is nothing to read yet, under its title, with a button to add a source and one to
  import an OPML file, and the column beside it is empty

#### Scenario: Done, on a phone

- **WHEN** a person has gone through the five on a phone
- **THEN** the logo beside the title still opens the sidebar
