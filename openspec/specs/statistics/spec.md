# statistics Specification

## Purpose
What Read counts of a person's reading, on their own server: the numbers of a period, what stands out in them, and the page that shows them.

## Requirements

### Requirement: Counting what happens

Read SHALL count by the hour, on its own server only, the articles that arrive and are opened by source, those chosen
for the five and opened, searches and questions by where they came from, the tools agents call, the AI's requests and
tokens by task and model, and the sources fetched. It SHALL NOT keep there a title, a search or a question. The numbers
SHALL outlive the articles.

#### Scenario: An article read and then deleted

- **WHEN** an article the person opened is deleted because its source wrote many more
- **THEN** the statistics still count it as arrived and as opened

#### Scenario: Following a source

- **WHEN** a source is followed and brings articles published months before
- **THEN** only those of the 48 hours before the fetch count as arrived

#### Scenario: A search while typing

- **WHEN** a list is searched again and again as the person types a word
- **THEN** one search is counted

### Requirement: Statistics of a period

`GET /api/v1/stats`, the MCP tool `reading_stats` and `otr stats` SHALL give, for 7, 30 or 365 days or all, in the days
of the time zone asked for: what arrived, was opened and was kept, day by day and against the period before; the hours
of the week; the five, the sources, the memory, searches and questions, newsletters, OpenTodo, the AI and the server.
They SHALL say since when anything was counted, and SHALL NOT compare with a period that was not.

#### Scenario: Counting began last week

- **WHEN** the person asks for 30 days and the counting began a week ago
- **THEN** the answer says since when, and has no period before

### Requirement: Insights

The statistics SHALL say what stands out, by rules and without an AI, only when there are enough numbers for it, and
the page SHALL offer what to do where there is something to do.

#### Scenario: Sources never opened

- **WHEN** at least three sources brought articles in 30 days and none was opened
- **THEN** the page says how many and how much they brought, and opens the Sources page on them

### Requirement: The cost of the AI

The statistics SHALL give the cost of the AI only with the prices the person wrote for a million tokens of each model,
and SHALL NOT look prices up.

#### Scenario: No price

- **WHEN** no price was written for the models used
- **THEN** the tokens are shown and no cost is

### Requirement: The statistics page

The page SHALL be at `/statistics`, reachable from Explore, in every language of the app. Each chart SHALL have a text
alternative, and its numbers SHALL be in a table on the page. On the demo it SHALL say that the reading is an example.

#### Scenario: A new server

- **WHEN** nothing was counted yet
- **THEN** the page says that the counting begins now, and shows no empty chart
