## ADDED Requirements

### Requirement: Watching the web

A watcher of words SHALL be able to look on the whole web too, off until the person turns it on, with the search engine they set up
(see `settings`). It SHALL make one search when turned on and then one every 8 hours, and at most 10 watchers SHALL look there. It
SHALL send the engine the words, the language and the age of the pages wanted, and nothing else about the person.

Of the pages the engine names, only one that is an article of the last 14 days with every word of the watcher SHALL come in, at most 10 a
search: never one without a date, one of a site the person follows or refused, or a page looked at before. It
SHALL be an article as any other, under the name of its site, and what the watcher tells SHALL include it. The pages SHALL be
opened as any source: no private address unless the owner allows it. The results of the engine SHALL NOT be stored.

An engine that refuses SHALL be said over the watcher's list. Words that the web cannot be asked for, such as `source:` or a filter,
SHALL be refused. Turning it off or removing the watcher SHALL take away what it alone found there and the person neither
opened nor kept. An agent MAY turn it on or off. It SHALL be closed on the public demo.

#### Scenario: A subject on the web

- **WHEN** a person has the watcher "James Webb" look on the web, and a site they do not follow wrote about it yesterday
- **THEN** that article is in the watcher's list under the name of that site, and a dot says that it is new

#### Scenario: Three times a day

- **WHEN** a watcher looked on the web 2 hours ago
- **THEN** no search is made, also after a restart of the server

#### Scenario: Not an answer

- **WHEN** the engine names an article of last year, one that lacks a word, and one without a date
- **THEN** none of them comes in, and they are not opened again at the next search

#### Scenario: No engine

- **WHEN** a person without a search engine turns it on
- **THEN** Read asks for one there and then, and the API answers 409 `no_engine`

#### Scenario: The searches are finished

- **WHEN** the engine says that the month's searches are finished
- **THEN** the watcher's list says so, with a way to change the engine

#### Scenario: Turned off

- **WHEN** the person turns it off after opening one of the five articles it found
- **THEN** the one they opened stays and the others go

#### Scenario: Signed out

- **WHEN** a request without a sign-in adds a watcher of the web
- **THEN** the answer is 401 and nothing is searched
