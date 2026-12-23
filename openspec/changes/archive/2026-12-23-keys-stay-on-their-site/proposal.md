# Keys stay on their site

## Why

A redirect from an AI provider, a speech service, a trace collector or a linked OpenTodo was followed anywhere. Go drops
`Authorization` for another domain only, and never a header such as `x-api-key` or the body, so a key, a token or the
text of an article could reach an address the owner never chose.

## What Changes

- A request that carries a key, a token or the owner's text follows a redirect only on the same site: same host and
  port, or from http to https on the usual ports. Elsewhere the redirect is the answer, and counts as a failure.
- Reading feeds, pages, images and sound is unchanged: they carry no key.

## Capabilities

### Modified Capabilities

- `server`: a key goes only to the service it is for.

## Impact

`internal/outbound` (`onItsSite`), used by `Send`, `ForModel`, `ForSound` and `ForCollector`; the threat model.
