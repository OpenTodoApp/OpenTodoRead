## MODIFIED Requirements

### Requirement: The server says what it is

`GET /api/v1/status` SHALL be public and answer the version and whether this is the demo. It SHALL hold no data of
anyone. On the demo every answer SHALL carry `X-Robots-Tag: noindex, nofollow`, so search engines leave its sample articles
out; a server that is not the demo SHALL NOT send it. The demo's first page and its banner SHALL lead to the project's website.

#### Scenario: The demo

- **WHEN** the server runs with `OTR_DEMO=true`
- **THEN** the status says `demo: true` and the app shows a banner saying it is a public demo

#### Scenario: From the demo to the website

- **WHEN** a visitor is on the demo's first page or in its app, on a computer or a phone
- **THEN** a link labelled "read.open-todo.app" opens the website in a new tab; a server that is not the demo shows no such
  link there

#### Scenario: A search engine finds the demo

- **WHEN** a page of the demo, a sandbox of a visitor or its API is asked for
- **THEN** the answer carries `X-Robots-Tag: noindex, nofollow`

#### Scenario: The server cannot read its database

- **WHEN** the database does not answer
- **THEN** `/healthz` answers 503 `unavailable` and the container is unhealthy
