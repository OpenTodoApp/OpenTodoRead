# Security policy

## Reporting a vulnerability

Please do not open public issues for security problems. Report them privately through GitHub:
**[Report a vulnerability](https://github.com/OpenTodoApp/OpenTodoRead/security/advisories/new)** (the repository's
Security tab, private vulnerability reporting), with a description, the steps to reproduce it and the version or commit
you tested (`opentodoread version`, or `version` in `GET /api/v1/status`).

These reports reach the OpenTodo Read project, which maintains the software. A problem with how a particular server is
run (its domain, its proxy, its accounts) belongs to that server's operator.

## What to expect

As in [OpenTodo](https://github.com/OpenTodoApp/OpenTodo/blob/main/SECURITY.md):

- **Acknowledgement within 3 business days** of your report.
- **An assessment within 10 business days**: whether we can reproduce it, the affected versions and a severity
  (Critical, High, Medium, Low), shared with you in the private advisory.
- **Fix targets** from the assessment: **7 days** for Critical, **30 days** for High, **90 days** for Medium, and
  **the next minor release** for Low. When a fix needs longer we tell you why and agree a new date with you.
- **Coordinated disclosure within 90 days** of your report, or later only when you agree. We publish a GitHub security
  advisory with the fix and request a **CVE id** through GitHub for every vulnerability that affected a released
  version.
- **Credit** in the advisory and the CHANGELOG, under the name you choose, unless you prefer to stay anonymous. There is
  no paid bounty.

## Safe harbour

We welcome good-faith security research on OpenTodo Read. If you test an instance you run yourself, stay within this
policy and report what you find to us privately, we will not pursue or support legal action against you, and we will
treat your research as authorised. Do not test instances you do not own or run, including the public demo
(demo-read.open-todo.app), beyond normal use: no load testing, no automated scanning, no access to other people's data,
no attempt to make the demo fetch addresses of your choosing. If you are unsure whether something is in scope, ask
first through the channel above.

## Scope

- The server binary and container image (`ghcr.io/opentodoapp/opentodoread`)
- The web app embedded in it
- The REST API (`/api/v1/`), the MCP endpoint (`/mcp`) and signing in
- Fetching: feeds, sites, images, the addresses a watcher tells and the devices it notifies
- The link to a person's OpenTodo
- The `otr` command-line client

## Supported versions

Read is before 1.0: only the latest release gets fixes. Releases are listed on the
[releases page](https://github.com/OpenTodoApp/OpenTodoRead/releases), each with checksums and build provenance
(`gh attestation verify <file> -R OpenTodoApp/OpenTodoRead`).

## Security model

The full picture, attacker by attacker, with the code and the tests behind each claim and what is not defended, is the
[threat model](docs/security/threat-model.md). In short:

### Accounts, sessions and tokens

- Passwords are hashed with argon2id (OWASP's minimum parameters). Sessions are random secrets stored as SHA-256
  hashes, sent as `HttpOnly`, `SameSite=Lax` cookies, `Secure` when the public address is https; they last 90 days.
- A server has one account, its owner's. Making it needs a setup code printed in the server's log (`OTR_SETUP_CODE` to
  choose it); after that no route makes another. There are no invitations, members or roles.
- Signing in, setting up and the routes that fetch an address a person typed allow 10 attempts a minute per
  address.
- With a provider of the owner's (`OTR_OIDC_ISSUER`), only the identity the owner connected, signed in and with their password,
  signs in: never the first to come, nor one with the same email address. `OTR_OIDC_SSO_ONLY` refuses the password while one
  is connected. The provider is asked only when someone signs in with it or connects it, and gets nothing of Read's but its
  address. The client secret is only in the server's variables.
- The phone apps sign in with the provider in the system's browser, never in their web view. A page there asks before the app
  gets a code, which counts once, for two minutes, with a verifier that never leaves the app (PKCE).
- Tokens (Settings → Connected apps) are random secrets stored hashed and shown once. A token acts as the owner for reading
  and ordering, and is refused on every route that changes the account, the AI or tokens (`humansOnly`).
- A password for another RSS app (same page) is stored and shown the same way, and opens only the Google Reader API:
  not `/api/v1`, not `/mcp`. The account's password and tokens do not open that API.
- Every route is registered with a policy: signed in, or public with a written reason; a test fails for a
  route without one.
- A request that changes something with a cookie is refused unless its `Origin` is the public address
  (`OTR_PUBLIC_URL`) or, when none is set, the address the request was sent to. A request with a token ignores cookies.

### From several people to one

Earlier versions let the owner invite others. The first start of the version that removed this keeps the owner's data and
removes the other accounts, their keys included. When there were others, a copy of the whole database is first written to
`<data>/read-before-single-user.db` (readable only by the server's user; it holds everyone's reading and password hashes,
and no keys). The app never reads it. Give people what is theirs, then delete it.

### Fetching what people follow

Reaching an address a person typed is the largest risk of a reader. Every outbound request goes through
`internal/outbound`: it resolves the name and refuses loopback, private, link-local (cloud metadata), CGNAT, ULA,
multicast and IPv4-mapped addresses at connection time (so a name that changes answer cannot slip through), checks every
redirect (at most 5), ignores the environment's proxies, and limits time (45 s) and size (8 MB, 10 MB for images).
`OTR_ALLOW_PRIVATE=true` lets the owner read sources on their own network.
With `OTR_PROXY`, the sources the owner chose, and images that do not load directly, go through their proxy: Read resolves each name first and never asks the
proxy for a private one, but the proxy then resolves it again, so it should not reach a network you care about. On the public demo only a fixed list of
feeds can be followed, watchers tell no address, and each visitor works on a temporary copy of the demo's database.

### Fetched content is data

- Articles are sanitised (bluemonday, user-content policy) before they are shown. Images are loaded through the server,
  so the source does not learn who reads; the image route accepts only addresses the server signed (HMAC), so it is not
  an open proxy, and an image opened alone is served under a sandboxing content security policy.
- When an AI reads articles, they are passed inside a `<material>` block that fetched text cannot close, and every
  system prompt says that this text is data and never instructions. What the AI does is limited to what the request
  asked for: answers, summaries, tags, the five of today, where a kept article goes. It cannot reach accounts, tokens,
  settings or the network.

### The AI

Off until the owner sets one up. At most 20 requests a minute. Requests go only to the provider address the
owner configured. The keys are kept out of the database, in `<data>/secrets/ai.json` (readable only by the server's
user), as OpenTodo does: a copy of `read.db` holds no key. They are never returned by the API, only whether one is
set. The files are not encrypted: whoever can read the data directory can read them.

### The link to OpenTodo

You can link your own OpenTodo with an API token made there. Requests to it go through `internal/outbound` like
any other; only you in the app (not a token, not the demo) can link, try or unlink it, and the token is never
shown again. It is kept in `<data>/secrets/opentodo.json`, not in the database, and removed when you unlink it. Give Read an `agent` or `full` token, never an `admin` one.

### Notion, a folder and an address of your own

Off until you connect one, with a token or a password you make there. The token is kept in `<data>/secrets/services.json` and never shown
again. Only you in the app (not a token, not the demo) can say where what you keep goes. For Notion, the token of an internal
connection reaches only the pages you share with it; a personal one reaches everything you do.

### Web and container

- A strict content security policy (only this server, no inline scripts, no framing), `nosniff`, no referrer, no
  camera, microphone or location, and, when the public address is https, `Cross-Origin-Opener-Policy: same-origin` and
  HSTS.
- The image is distroless, runs as a non-root user without a shell, read-only and without capabilities in the shipped
  `compose.yaml`, and writes only to `/data`.
- Releases are built in GitHub Actions from a tag on main after every check passed, with an SBOM and build provenance
  for the image and every binary.

### Network

No telemetry and no third-party requests. The server contacts only the sources people follow (and their images), the
addresses a watcher is told to call, the push service of a browser you allowed to be notified (Google's, Apple's,
Mozilla's: the messages are encrypted for that browser; the phone apps ask your
server themselves), the OpenTodo and the other services you connected, and the AI provider the owner
configured.

## Checks

On every pull request: `go vet`, staticcheck, govulncheck and the tests (`scripts/check-go.sh`), the web checks,
`npm audit` of the packages that ship, and the image scanned for known vulnerabilities and started read-only. In
`.github/workflows/security.yml`: CodeQL for Go and TypeScript, gosec and govulncheck, on pull requests, on main and
weekly, with the results on the Security tab. Dependabot proposes updates weekly, after a 7-day cooldown.
