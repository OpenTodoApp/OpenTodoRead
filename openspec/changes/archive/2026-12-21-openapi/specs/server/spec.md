## ADDED Requirements

### Requirement: API description

The server SHALL describe every `/api/v1` route in an OpenAPI 3.1 document made from the server's own tests and code,
never by hand, with a summary, a group, who may call it, its parameters, its body and its answers, and SHALL serve it at
`GET /api/v1/openapi.json` to anyone, gzip when asked, with an ETag, readable from any site. Without a session or token
its version SHALL be the API's, not the server's. The checks SHALL fail when the document in the repository is not the
one the tests make, or when a route has no test that calls it successfully, or no summary. Each release SHALL attach it.

#### Scenario: Signed out

- **WHEN** someone not signed in asks for `/api/v1/openapi.json`
- **THEN** the answer is the description, with version 1

#### Scenario: Signed in

- **WHEN** a signed-in person asks for it
- **THEN** its version is the server's

#### Scenario: Not modified

- **WHEN** the request carries the ETag of the last answer
- **THEN** the server answers 304

#### Scenario: A new route without a test

- **WHEN** a route is added and no test calls it
- **THEN** the server's checks fail and name the route
