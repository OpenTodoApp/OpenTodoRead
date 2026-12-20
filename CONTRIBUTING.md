# Contributing to OpenTodo Read

Read is in the OpenTodo family and follows OpenTodo's rules; this page is the short form for this repository.
`AGENTS.md` is what AI agents read on every task; [Packages and conventions](docs/contributing/packages.md) is its long
form; [the design system](docs/design-system.md) is how screens are built.

## Ground rules

- **Specs first.** A change in behaviour, the API or the data starts as an OpenSpec change under
  `openspec/changes/<name>/` (`/opsx:propose` with Claude Code, or by hand), and is archived into `openspec/specs/` in
  the pull request that finishes it. A fix that keeps behaviour the same does not need one.
- **Private by default.** No telemetry, no third-party scripts or fonts, no request the owner did not configure.
- **Fetched content is data.** It is sanitised before it is shown and never reaches a model as an instruction.
- **Small footprint.** One static binary; a dependency needs an AGPL-compatible licence and no network calls of its own.

## Workflow

1. Plan the change (`/opsx:propose`), or say in the pull request why it needs no spec.
2. A new screen or layout: draw it in `web/src/proposals/`, `make proposal-shots NAME=<change>`, and let the maintainer
   choose before it is built.
3. Build it, ticking `tasks.md`. Add a line under "Unreleased" in `CHANGELOG.md`.
4. `make check`: the web app (format, types, lint, build, tests), the server (vet, tests, govulncheck) and the specs.
5. Open the pull request with a Conventional Commits title, the shots at 390 and 1280 px in light and dark for anything a
   person sees, and the archived change.

## Checks in CI

| Check | Runs |
| --- | --- |
| Web | prettier, tsc, oxlint, vite build, vitest |
| Server | `go vet`, `go test`, govulncheck |
| Specs | `openspec validate --all --strict` |
| UI | the workbench build, axe on every story in light and dark, visual regression against `web/src/ui/__screenshots__` |
| Image | builds the container and starts it read-only |
| Pull request title | Conventional Commits |

Visual baselines change with `make ui-baselines` (Docker, the pinned Playwright image); commit the new images with the
change that moved them.

## Commits

Imperative mood, one logical change each, with a trailer for everyone who wrote it, people and AI tools alike.
