## MODIFIED Requirements

### Requirement: Changes come only from the app's own address

A request that is not GET or HEAD SHALL be refused with 403 `wrong_address` unless its `Origin` is the public address
(`OTR_PUBLIC_URL`). When no public address is set, its `Origin` SHALL be the address the request was sent to (`Host`),
over http or https. A request with a token needs no `Origin`.

#### Scenario: Another site

- **WHEN** a page on another site makes a browser send a POST to the server
- **THEN** the answer is 403 and nothing changes

#### Scenario: A home server with nothing set

- **WHEN** no public address is set and the owner opens `http://192.168.1.5:8080` and, later, the server's domain over
  https
- **THEN** they sign in at both, and over https, behind a proxy on a private network, the cookie is `Secure`

#### Scenario: A link back from OpenTodo

- **WHEN** no public address is set and an article is sent to OpenTodo with a link to Read
- **THEN** the link opens the address the owner last signed in at
