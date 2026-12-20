# Design

## Decisions

**D1. One source, many readers.** A feed is a row of `sources`, fetched once; who follows it is in `subscriptions`;
read and saved are per person in `item_states`. A source nobody follows is removed with its items, except that items
someone saved stay until then.

**D2. Every outbound request goes through `internal/outbound`.** The address is checked after the name is resolved,
just before connecting, so a DNS answer cannot point it at the server's own network. Redirects are checked the same
way. No proxy from the environment. 8 MB and 45 s at most. `OTR_ALLOW_PRIVATE=true` lets a home server read feeds on
its own network.

**D3. Content is sanitised once, when it is stored** (`internal/content`: bluemonday's UGC policy, links with
`noreferrer`, no `srcset`, styles or scripts). Images are rewritten to `/api/v1/image?u=…&s=…`, signed with a key kept
in the database, so the route fetches only images of stored articles and is not an open proxy. The app's content policy
already blocks any other origin.

**D4. Polite fetching.** Every 30 minutes by default, with `If-None-Match` and `If-Modified-Since`. After a failure the
wait doubles, up to a day. 500 items per source are kept, besides saved ones.

**D5. Accounts.** argon2id (19 MiB, 2 passes), sessions as the SHA-256 of a random cookie (`__Host-read` over https),
10 attempts a minute per address on every route that takes a secret. The client address is the connection's, or the
last `X-Forwarded-For` entry when the connection comes from a private address (Coolify's proxy).

**D6. The demo.** `POST /api/v1/demo` makes an account without a password that follows the feeds in
`internal/server/demo.go` and goes after a day with everything that is only its own. On the demo, setup, sign-in with
a password, invites, password changes and OPML import are refused, and a source can be added only from that list.

## Dependencies

| Dependency | Licence | Size | Why |
| --- | --- | --- | --- |
| `golang.org/x/crypto` | BSD-3-Clause | argon2 only, about 40 KB | password hashing |
| `golang.org/x/net` | BSD-3-Clause | html and charset, about 400 KB | discovering feeds, cleaning HTML, old encodings |
| `github.com/microcosm-cc/bluemonday` | BSD-3-Clause | about 300 KB | the sanitiser, well known |

The web app is 77 KB of JavaScript gzip on first load.

## The screens

The reader's one main action is reading the next article. At 1280 px: sources, list and article side by side. At
390 px: the list, with sources in a menu at the top; an article replaces the list and has Back.
