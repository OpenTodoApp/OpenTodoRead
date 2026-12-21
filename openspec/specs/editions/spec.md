# editions Specification

## Purpose
Stories that group the same news from different sources without AI, and the edition: what arrived since the last one, with an end.

## Requirements

### Requirement: Stories

An article SHALL join the story of the most similar article from another source published within 48 hours, when
they say the same thing, or start a story with it. An article SHALL stay in the story it joined. A story SHALL span at
most 72 hours: an article SHALL NOT join a story when that would put its articles more than 72 hours apart.

#### Scenario: The same news twice

- **WHEN** two sources publish the same news on the same day
- **THEN** both articles are in one story

#### Scenario: One source

- **WHEN** a single source publishes two similar articles
- **THEN** they are not put in a story together

#### Scenario: News that goes on

- **WHEN** an article each day is closest to the one of the day before, for six days
- **THEN** the first three days are one story, and the later days start another

### Requirement: The edition

The edition SHALL show the unread articles fetched since the person last finished one, at most three days back and 24
hours the first time, one entry per story with the news most sources cover first, at most 15 entries, and SHALL
count those it leaves out.

#### Scenario: A story leads

- **WHEN** three sources covered one news and one source another
- **THEN** the edition shows the first news first, with three sources

### Requirement: Finishing the edition

Finishing the edition SHALL mark read the articles it showed, only from sources the person follows, and the next
edition SHALL start from that moment.

#### Scenario: A late article

- **WHEN** an article arrives while the person reads the edition, and then they finish it
- **THEN** that article stays unread and is in the next edition

### Requirement: The edition for agents

The edition SHALL be available through the API, the MCP tool `get_edition` and `otr edition`.

#### Scenario: From a terminal

- **WHEN** a person runs `otr edition -done`
- **THEN** the edition's articles are marked read
