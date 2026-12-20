# Foundation: a server, an app and a demo that do nothing yet, safely

## Why

OpenTodo Read starts empty. Before sources and reading, it needs what every app of the family has: one container, the
same security defaults as OpenTodo, CI that checks everything, and a public demo at demo-read.open-todo.app.

## What Changes

- A Go server in one static binary: health check, a public status route, the built web app, OpenTodo's security headers,
  changes accepted only from the app's own address, and every route signed in unless a reason makes it public.
- A SQLite database in `/data`, with migrations.
- A web app (React, Vite, Tailwind, OpenTodo's colours) that shows the name, an empty state, the version, and a banner on
  the demo. English and Italian, light and dark.
- A read-only, unprivileged Docker image, `compose.yaml`, `coolify.yaml` and the demo through `OTR_DEMO=true`.
- CI: pull request title, web checks and tests, server checks and tests, the image starting read-only, specs.

Out of scope: accounts, sources, fetching, reading, AI, CLI, MCP, the API beyond status. This is stage 0 of PLAN.md.

## Capabilities

### New Capabilities

- `server`: how the server starts, answers, protects itself and says what it is.

## Impact

A new repository. No data to migrate.
