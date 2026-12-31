## ADDED Requirements

### Requirement: A folder of podcasts

A folder SHALL be one of podcasts alone when it has a podcast and every source in it that has items is a podcast. A
source with no item yet SHALL NOT change what the folder is. A folder where no source is a podcast, and one where a
source that has items is not, SHALL open its list of articles.

#### Scenario: A source with nothing yet

- **WHEN** a person opens a folder of two podcasts and a source that has no item yet
- **THEN** they are at the podcasts' place

#### Scenario: A blog that is all read

- **WHEN** a person opens a folder of a podcast and a blog whose articles are all read
- **THEN** they see the folder's list of articles

#### Scenario: Nothing anywhere

- **WHEN** a person opens a folder whose sources have no item yet
- **THEN** they see the folder's list of articles
