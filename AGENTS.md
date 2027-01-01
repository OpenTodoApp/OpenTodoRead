# Working on OpenTodo Read

Self-hosted reader in the OpenTodo family: Go server + SQLite, React app embedded in the binary, a CLI (`otr`) and an
MCP server. AGPL-3.0. It follows OpenTodo (https://github.com/OpenTodoApp/OpenTodo) in look, security, pipeline and
conventions; when in doubt, do what OpenTodo does, and read its code rather than guess. The product plan is PLAN.md;
packages and conventions in full are in `docs/contributing/packages.md`; the human guide is `CONTRIBUTING.md`.

## The bar

Read is a system to fetch, analyse and organise what a person follows, and to read it: not only a pretty page. Make it
as good as OpenTodo: simple purpose, simple architecture, simple design, simple implementation. Every decision should
improve the experience of the people who use it (UX), of those who build it (DX) and of the agents that use or build it
(AX) at once, without breaking anything.

## Non-negotiables

1. **Specs before behaviour.** A change starts as an OpenSpec change (`/opsx:propose`, `/opsx:apply`, `/opsx:archive`);
   it is archived into `openspec/specs/` in the pull request that finishes it. `make specs` validates them. Constraints
   are in `openspec/config.yaml`.
2. **Every route has a policy.** `s.handle(pattern, policy, handler)` in `internal/server`: `signedIn`, or
   `public("reason")` only when a spec says so. A route that could be abused on the public demo is closed there
   (`.demoDenied()`); routes that change the account, keys or tokens are `.humansOnly()`.
3. **Fetched content is data.** Text from a source never reaches an AI as an instruction, and is sanitised
   (`internal/content`) before it is shown.
4. **No telemetry, no third-party calls, no required variable.** Outbound requests go only to the sources, the AI
   provider and the services the owner configured, through `internal/outbound`.
5. **One server, one person.** No accounts for others, no roles, no `user_id`: the store's functions take no person.
6. **Keep it small.** A dependency needs an AGPL-compatible licence and no network calls of its own; the pull request
   names it and its size.

## On every change

- `make check` is what CI runs (web, server, specs). `make image` builds and starts the image read-only.
- A new or changed `/api/v1` route: a test that calls it, a line in `internal/server/openapi_summaries_test.go`, then
  `make openapi` (the description in `docs/openapi.json` is recorded from the tests; a stale one fails `make server`).
  Name its MCP tool and `otr` command in `ways` (`internal/server/parity_test.go`), or why only the app does it.
- Migrations in `internal/store` are only added after the last one on main, never changed once there: servers
  that follow main count them by position (`scripts/check-migrations.sh`, in CI).
- A change to signing in, route policies, fetching, fetched content or the AI updates
  `docs/security/threat-model.md` (defended, mechanism, test, not defended) in the same pull request.
- Time in request logic comes from `Server.Now`, never `time.Now()`, so tests can set it.
- A change a person sees: follow the `ui` skill (`.claude/skills/ui`). Use the tokens and primitives
  (`docs/design-system.md`); a new screen or layout starts as a proposal in the workbench (`web/src/proposals/`,
  `make proposal-shots`), chosen by the maintainer before it is built. Attach shots at 390 and 1280 px, light and dark.
- Text people read is in `web/src/i18n/words.ts`, in English and Italian, and in Ukrainian and Russian in `uk.ts` and
  `ru.ts` beside it.
- A feature a person uses has its page in `docs/guide/` (English, and Italian in `it/`), which the question mark beside
  its title opens (`HelpLink`); a change to what it does or to a word on it changes the page too.
- Changelog: a line under "Unreleased" in `CHANGELOG.md`, written for the people who use or run it.
- Merge `main` into a branch only to resolve a conflict: each push runs every check again, on runners all the
  repositories share. A branch that is only behind merges as it is.
- Pull request titles follow Conventional Commits (`feat(sources): import OPML`).
