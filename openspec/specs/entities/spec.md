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

A person SHALL see what an article is about and list the articles about one entity. The sidebar SHALL list the entities
most articles they follow of the last seven days are about, leaving out those of one article only.

#### Scenario: From an article to the others

- **WHEN** a person opens an article about SQLite and chooses SQLite
- **THEN** the list shows the articles about SQLite

### Requirement: Entities for agents

The MCP server SHALL list what is talked about and filter articles by an entity's name, and `read_article` SHALL say
what an article is about.

#### Scenario: An agent asks by name

- **WHEN** an agent lists articles about "sqlite"
- **THEN** it gets the articles about SQLite
