## ADDED Requirements

### Requirement: The picture of an article

An article in a list SHALL say where its picture is when it has one: the picture its feed gives with it, else the first
in its text large enough to stand for it, else the first of its page once that is read. The address SHALL be this
server's own, so that the source does not learn who reads. An article without a picture SHALL say none, and a letter
SHALL have none.

#### Scenario: The feed gives a picture

- **WHEN** a feed gives an article a picture beside its text
- **THEN** the article in the list has that picture, at an address of this server

#### Scenario: A picture in the text

- **WHEN** a feed gives no picture, and the article's text starts with a dot of one pixel that counts readers and goes on with a photograph
- **THEN** the article in the list has the photograph

#### Scenario: No picture

- **WHEN** neither the feed nor the text has a picture
- **THEN** the article says none, and its list is whole

#### Scenario: Read from its page

- **WHEN** an article without a picture is read whole from its page, which has one
- **THEN** the article has the page's picture from then on

#### Scenario: Signed out

- **WHEN** someone who is not signed in asks for the address of a picture
- **THEN** the server refuses
