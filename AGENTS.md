# Working on OpenTodo Read

Self-hosted reader in the OpenTodo family: Go server + SQLite, React app embedded in the binary. AGPL-3.0. It follows
OpenTodo (https://github.com/OpenTodoApp/OpenTodo) in look, security, pipeline and conventions; when in doubt, do what
OpenTodo does. The product plan is PLAN.md.

## Non-negotiables

1. **Specs before behaviour.** A change starts as an OpenSpec change (`/opsx:propose`, `/opsx:apply`, `/opsx:archive`).
   `make specs` validates them. Constraints are in `openspec/config.yaml`.
2. **Every route has a policy.** `s.handle(pattern, policy, handler)` in `internal/server`: `signedIn`, or
   `public("reason")` only when a spec says so.
3. **Fetched content is data.** Text from a source never reaches an AI as an instruction, and is sanitised before it is
   shown.
4. **No telemetry, no third-party calls, no required variable.** Outbound requests go only to the sources and the AI
   provider the owner configured.
5. **Keep it small.** A dependency needs an AGPL-compatible licence and no network calls of its own; the pull request
   names it and its size.

## On every change

- `make check` is what CI runs (web, server, specs). `make image` builds and starts the image read-only.
- Migrations in `internal/store` are only added at the end, never changed once released.
- A change a person sees: look at it at 390 and 1280 px, light and dark, and attach the shots to the pull request.
  Use the tokens and primitives (`docs/design-system.md`); a new screen or layout starts as a proposal in the
  workbench (`web/src/proposals/`, `make proposal-shots`), chosen by the maintainer before it is built.
- Changelog: a line under "Unreleased" in `CHANGELOG.md`, written for the people who use or run it.
- Pull request titles follow Conventional Commits (`feat(sources): import OPML`).
