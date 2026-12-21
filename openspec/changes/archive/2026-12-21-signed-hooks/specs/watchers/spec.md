## MODIFIED Requirements

### Requirement: Notifying

A watcher MAY have an https address. When new matching articles arrive, the server SHALL send that address one POST
with the watcher's name and the new articles' titles and links, at most once every 5 minutes per watcher. The request
SHALL go only to that address, through the same guard as every outbound request (no private or local addresses unless
the owner allowed them). Every POST SHALL be signed as Standard Webhooks sign (`webhook-id`, `webhook-timestamp`,
`webhook-signature`) with a key of the server's, shown and renewed in the app only. On the public demo a watcher SHALL
NOT have an address.

#### Scenario: A match arrives

- **WHEN** an article matching a watcher with an address is fetched
- **THEN** within 5 minutes the address receives one POST naming the watcher and the article

#### Scenario: A private address

- **WHEN** a person gives `http://127.0.0.1/hook` on a server that does not allow private addresses
- **THEN** the server refuses the watcher with 400

#### Scenario: Checking where a call came from

- **WHEN** the address receives a POST
- **THEN** its `webhook-signature` is the HMAC-SHA256, with the key the app shows, of the id, the timestamp and the body
