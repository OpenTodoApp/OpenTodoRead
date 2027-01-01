## ADDED Requirements

### Requirement: The whole text from a person's own service

A person SHALL be able to give a source the address of a service of their own, with `{url}` where the address of an article goes. Whenever
the page of an article of that source would be read, the service SHALL be asked first, with the rules of a source, and its answer
SHALL be treated as a page: made safe, used only when longer than the feed's text, with the article's own address for its links. It SHALL
get the address of the article and nothing else, and no redirect of it to another site SHALL be followed. When it does not give the text, the article's own page
SHALL be read. The article SHALL say that its text is from the service. A text SHALL be looked at again only where it came from. None
SHALL be asked unless the person gave one, and the public demo SHALL take none. It SHALL be on the app, the API, the MCP server and the CLI.

#### Scenario: A page made by a script

- **WHEN** a source has a service and a person opens a cut article of it
- **THEN** they read the text the service gave, a line says so, and the article's own page is not asked

#### Scenario: The service is down

- **WHEN** the service answers with an error, is not reached, sends elsewhere, or gives no text
- **THEN** the article's own page is read, and a text that was there already stays

#### Scenario: An address that does not work

- **WHEN** a person saves an address without `{url}`, on a private network the owner did not allow, or that does not answer for the newest article
- **THEN** they are told which, and nothing changes

#### Scenario: Taking it away

- **WHEN** a person removes the service
- **THEN** the texts it gave stay, and articles are read from their own pages again
