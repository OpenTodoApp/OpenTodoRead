## ADDED Requirements

### Requirement: One card for an article

An article SHALL have the same card in the five, in every list and among similar articles: its source, how long it takes to
read, why it is here in a word or two when there is a reason, and its title; no text of the article. With a pointer or
the keyboard the card SHALL show its actions (later, a collection, skip, the thumbs) without covering its text, and resting on
the reason SHALL tell the whole of it. Without a pointer a button SHALL open a sheet with every reason and the same
actions by name.

#### Scenario: A reason in a word

- **WHEN** an article was chosen because the person opens most of what its source writes
- **THEN** its card says "Most read", and resting on it says how many in ten of which source

#### Scenario: On a phone

- **WHEN** a person taps the dots of a card
- **THEN** a sheet lists why the article is here and what can be done with it, and a decision closes it

## MODIFIED Requirements

### Requirement: Correcting the five

Every article SHALL offer "more like this" and "less like this", among its card's actions in every list and on its page,
and SHALL show which was given; the same one again SHALL take it back. A "less" on one of the five of today SHALL give the article's place to
the best candidate left; on any other article it SHALL leave the list as it is. A refused article SHALL NOT be
chosen again. Corrections SHALL weigh on the next choices, and the AI choosing by the person's prompt SHALL receive the recent corrections as data. The corrections
SHALL produce proposals the person answers yes or no, each asked once: more or fewer from a source, and a rule that
marks read the articles with a word the person keeps refusing. With the AI set up, the person SHALL be able to get
their prompt rewritten with what the corrections say, as a draft they choose to keep. Corrections, proposals and the
draft SHALL be available through the API, MCP and the CLI.

#### Scenario: Less like this

- **WHEN** a person says "less like this" on one of today's five
- **THEN** another article takes its place, and the refused one is not chosen again

#### Scenario: A rule proposed

- **WHEN** the person refused two articles with the same word in the title and wanted none with it
- **THEN** a proposal asks whether to mark such articles read from now on, and yes adds the rule

#### Scenario: A source proposed

- **WHEN** the person refused two more articles of a source than they wanted
- **THEN** a proposal asks whether to choose fewer from it, and yes lowers its weight in the choice

#### Scenario: A thumb on any article

- **WHEN** a person says "less like this" on an article that is not among the five
- **THEN** it stays in the list with its thumb shown, the five do not change, and it is not chosen for the next ones

### Requirement: The five explain themselves

Each of the five of today SHALL list the signals that chose it, each with a sentence a person can read and its weight, and
SHALL keep them once it is read. Its card SHALL say the strongest in a word or two, and the rest when asked. The day SHALL
be told beside the five, in the article's column until one opens, and after them where there is one column: how many
articles, read or not, and sources came in during the last day, what weighed in the choice, the next three in line, and how many are
still to read by folder, each a way to them. A person SHALL weigh each signal from off (0) to much more (2), and the weights SHALL change the next choice. "How
I choose" SHALL show the weights, what the thumbs taught per source, and the AI prompt. All of it SHALL be on the API,
the MCP server and the CLI.

#### Scenario: Why this one

- **WHEN** a person asks why an article is among the five
- **THEN** they see its signals as bars with a sentence each, and what a thumb up or down would change

#### Scenario: Why it was, once read

- **WHEN** a person has read one of the five
- **THEN** the API still says the signals that chose it, and what weighed in the choice does not change

#### Scenario: From the five to the rest

- **WHEN** a person chooses a folder under "Still to read"
- **THEN** the list shows the unread articles of that folder

#### Scenario: Turning a signal off

- **WHEN** a person sets "Newest" to off
- **THEN** recency no longer counts in the next choice, and "How I choose" shows it off

#### Scenario: A weight out of range

- **WHEN** an agent sets a signal to 3 or names an unknown signal
- **THEN** the request is refused with a reason

#### Scenario: The end of the day

- **WHEN** the five are read, put off or skipped
- **THEN** the page shows how many were read, the minutes, what was kept and what was learned, and asks whether to stop
  or take five more

### Requirement: Deciding on the five

One of the five of today that is skipped or put off SHALL leave the page, and SHALL still be out of it when the page is
loaded again; undo SHALL bring it back. One that was read SHALL stay, quieter, and open again. Progress SHALL count
all of them; the end of the day SHALL count as read only those read. The choice of today SHALL say which articles were
skipped, on the API, the MCP server and the CLI.

#### Scenario: Skipping one of the five

- **WHEN** a person skips the second of the five
- **THEN** it folds away, four are left and progress says 1 of 5

#### Scenario: Opened again later

- **WHEN** a person skipped one of the five and opens Read again the same day
- **THEN** the skipped one is not on the page
