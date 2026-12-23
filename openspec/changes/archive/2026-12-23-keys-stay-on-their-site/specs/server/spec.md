## ADDED Requirements

### Requirement: A key goes only to its service

A request that carries a key, a token, a signature or text the person sends to one service (the AI provider, a speech
service, a trace collector, a linked OpenTodo, a watcher's address, a push service) SHALL follow a redirect only on the
same site: the same host and port, or from http to https on their usual ports. Any other redirect SHALL NOT be followed
and SHALL count as the service's answer.

#### Scenario: A provider redirects elsewhere

- **WHEN** the AI provider answers a question with a redirect to another host, to a subdomain, or from https to http
- **THEN** neither the key nor the text is sent there, and the question fails with the status of the redirect

#### Scenario: A service moved to https

- **WHEN** a linked OpenTodo saved with an http address redirects to the same host over https
- **THEN** the redirect is followed and the link works
