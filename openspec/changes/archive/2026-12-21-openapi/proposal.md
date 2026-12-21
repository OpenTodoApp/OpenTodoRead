## Why

pixari: "Sempre tutto api, mcp, cli. E deve essere chiaro nel sito. Come opentodo pubblica le open api docs delle api".
OpenTodo publishes an OpenAPI 3.1 description generated from its code; Read has none, so its website cannot document
the API, and clients and agents have to guess. This is part of following OpenTodo's trail (PLAN.md).

## What Changes

- An OpenAPI 3.1 description of every `/api/v1` route, recorded from the server's tests (paths, parameters, bodies,
  answers by status, errors) plus the fields each handler reads from its body, a summary and group per route, and who
  may call it from its policy. Never edited by hand.
- Served at `GET /api/v1/openapi.json` without sign-in (public: it describes routes, not data), gzip, ETag, readable
  from any site; the server's version only to someone signed in.
- In the repository as `docs/openapi.json`, attached to each release; `make openapi` writes it, and the server checks
  fail when it is stale, when a route has no test or no summary.
- Echoes and related kept things choose among equal scores by id, so that the recording is the same on every run.
- Docs: `docs/api.md`; README, AGENTS.md, threat model.

Out of scope: describing the MCP tools in the same file (they describe themselves over MCP).
