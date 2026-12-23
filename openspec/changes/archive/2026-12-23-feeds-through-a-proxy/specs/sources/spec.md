## ADDED Requirements

### Requirement: Sources through a proxy

The owner MAY name an HTTP, HTTPS or SOCKS5 proxy in `OTR_PROXY`. A person SHALL then choose, for one source or many at
once, whether it is read through the proxy or directly, in the app, on the API, the MCP server and the CLI; directly is the
default. The feed and the articles' pages of a source read through the proxy SHALL come through it. A source being added
that does not answer directly, or refuses, SHALL be tried through the proxy, and remember it; an image that does not load
directly SHALL be asked through it. Without a proxy the choice SHALL NOT be offered and every source is read directly.

#### Scenario: One source that refuses the server

- **WHEN** a person sets a failing source to go through the proxy
- **THEN** it is fetched again soon through the proxy, and the other sources are still read directly

#### Scenario: Adding a site that refuses the server

- **WHEN** a person adds a site that answers 403 directly and its feed through the proxy
- **THEN** the source is added and read through the proxy from then on

#### Scenario: No proxy on the server

- **WHEN** `OTR_PROXY` is not set and an agent asks to read a source through the proxy
- **THEN** the answer is 409 `no_proxy`

### Requirement: What a proxy may be asked

The AI, the mailbox, OpenTodo and watchers' addresses SHALL never be reached through the proxy. The server SHALL resolve
the name of each request and redirect before asking the proxy, and SHALL NOT ask it for a private, local or special
address, or for a name it cannot resolve; when the owner allows the local network, sources there SHALL be reached directly.
The proxy's password SHALL NOT appear in a log or an error. Proxies named in the environment for other programs SHALL be
ignored.

#### Scenario: A private address

- **WHEN** a feed read through the proxy redirects to a name with a private address and the owner did not allow the local
  network
- **THEN** it is refused and the proxy is not asked for it

#### Scenario: The proxy does not work

- **WHEN** the proxy does not answer, or refuses the name and password
- **THEN** the source says that the proxy in `OTR_PROXY` is the problem

#### Scenario: A wrong address

- **WHEN** `OTR_PROXY` is not the address of a proxy
- **THEN** the server does not start, and says so without repeating it
