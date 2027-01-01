# entities Specification

## Purpose
People, organisations, places and topics read from articles when the owner turns it on, and what is talked about.

## Requirements

### Requirement: Reading articles for entities

When the owner has configured a model and turned tagging on, the server SHALL read new articles of the sources followed
for the people, organisations, places and topics they are about, each article once. A person, organisation or place
SHALL be kept only when its name is written in the article. With tagging off or no model, no article SHALL be sent.

#### Scenario: Tagging off

- **WHEN** a model is configured and tagging is off
- **THEN** no article is sent to the model

#### Scenario: A made-up name

- **WHEN** the model names a person the article does not name
- **THEN** the article is not said to be about that person

### Requirement: What is talked about

A person SHALL see what an article is about and open the page of each name, from which the articles about it are one
list. Explore SHALL list the names most articles they follow of the last seven days are about, leaving out those of one article only.

#### Scenario: From an article to the others

- **WHEN** a person opens an article about SQLite and chooses SQLite
- **THEN** its page opens with the other articles about it, and "All" shows them as a list

### Requirement: Entities for agents

The MCP server SHALL list what is talked about and filter articles by an entity's name, and `read_article` SHALL say
what an article is about.

#### Scenario: An agent asks by name

- **WHEN** an agent lists articles about "sqlite"
- **THEN** it gets the articles about SQLite

### Requirement: Names without an AI

Read SHALL find the people, organisations, places and other names in every article and everything kept, on the server,
without an AI and without a request to anyone, and again when a text changes. It SHALL NOT join two names of different
articles by guess. A name that the model or the person says more about SHALL keep what they said.

#### Scenario: A new article

- **WHEN** an article that says "Apple CEO Tim Cook" arrives and no AI is set
- **THEN** Tim Cook is among its names as a person, and Apple as another name

#### Scenario: A short form

- **WHEN** an article names "Sam Altman" once and then "Altman"
- **THEN** both count for Sam Altman; in an article that only says "Altman" the name is Altman, and the page of Sam Altman
  shows it among the names that resemble it

#### Scenario: Other languages

- **WHEN** an English article says "Italy" and an Italian one "Italia"
- **THEN** both are on the page of one name

### Requirement: The page of a name

Choosing a name SHALL open its page, with an address of its own: what it is, when known; the sentence that introduces it, with its
source; the names it appears with most, each leading to its own page; the person's highlights that name it; what they kept and the articles about it,
each with the sentence that names it; and the sources that write about it. Back SHALL return to where the person was. A part with
nothing in it SHALL be left out.

#### Scenario: From name to name

- **WHEN** a person opens Sam Altman from an article and chooses OpenAI beside it
- **THEN** the page of OpenAI opens, and going back twice is the article, where it was left

#### Scenario: Signed out

- **WHEN** the page of a name is asked for without a sign-in
- **THEN** the answer is 401

#### Scenario: A name that is not there

- **WHEN** the page of a name that does not exist is asked for
- **THEN** the answer is 404, and the app leads to the Atlas

### Requirement: The Atlas

The Atlas SHALL show the names that the person's articles and kept things have most, those of several sources before those
of one, drawn with who appears with whom and as a list, by kind when asked, and SHALL find a name by typing. Until there are names it SHALL say so
in one sentence.

#### Scenario: Looking for a name

- **WHEN** a person types "alt" in the Atlas
- **THEN** the names with a word that starts so are listed, those with more articles first

#### Scenario: A kind that does not exist

- **WHEN** the Atlas is asked for names of kind "planet"
- **THEN** the answer is 400

### Requirement: The person corrects a name

A person SHALL be able to say that two names are the same, what a name is, and that something is not a name. What they
say SHALL hold for the articles to come and SHALL be undone in the same place; no article is changed.

#### Scenario: The same one

- **WHEN** a person says that Altman is Sam Altman
- **THEN** the articles of both are on one page, and "Not the same" separates them again

#### Scenario: Not a name

- **WHEN** a person says that "Read More" is not a name
- **THEN** it is in no page, map, list or article any more, and Undo brings it back

### Requirement: The atlas for programs

The API, the MCP server and `otr` SHALL give the Atlas, the page of a name found by its name or its id, and the corrections
of the person.

#### Scenario: An agent asks about a person

- **WHEN** an agent asks for the page of "sam altman"
- **THEN** it gets the same names, highlights, articles and sources as the app shows
