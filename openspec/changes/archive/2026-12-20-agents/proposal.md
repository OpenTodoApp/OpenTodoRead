# For agents and scripts

## Why

PLAN.md promises a reader that agents use as well as people: a CLI, an MCP server and an API. The app's REST API is
already there; what is missing is a way to sign in without a browser, an MCP server, and a command for the terminal.

## What Changes

- Tokens: a person makes named tokens in Settings; the secret is shown once. A token signs requests in as that person
  with `Authorization: Bearer`, needs no Origin (a browser never sends it by itself), and cannot change accounts,
  people, the AI or tokens.
- MCP at `/mcp`: Streamable HTTP, stateless, JSON answers. Tools: list_sources, list_articles, read_article,
  list_labels, mark_read, save_articles, label_articles, add_rule. Only a token opens it.
- `otr`, a command: login, whoami, sources, list, read, mark, save, add, ask, mcp. Only the standard library.

## Capabilities

### New Capabilities

- `agents`: tokens, the MCP server and the CLI.

## Impact

Migration 5: table `tokens`. A new policy flag, `humansOnly`, on account, people, AI and token routes. No new
dependency.
