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

A new idea starts in [Discussions](https://github.com/OpenTodoApp/OpenTodo/discussions/categories/ideas), shared by the OpenTodo apps, where people vote for it. One that is picked
becomes an issue here, and that is the moment to build it. Bugs go straight to the issues.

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
| Security scans | CodeQL (Go, TypeScript), gosec, govulncheck, results on the Security tab (`.github/workflows/security.yml`) |

Visual baselines change with `make ui-baselines` (Docker, the pinned Playwright image); commit the new images with the
change that moved them.

## Security

A change to signing in, route policies, fetching, fetched content or the AI updates the
[threat model](docs/security/threat-model.md) in the same pull request: what it defends, the mechanism, the test, and
what it does not defend. Vulnerabilities are reported privately ([SECURITY.md](SECURITY.md)). Everyone follows the
[code of conduct](CODE_OF_CONDUCT.md).

## Commits

Imperative mood, one logical change each, with a trailer for everyone who wrote it, people and AI tools alike.

## Releasing

A tag `vX.Y.Z` on main is a release (`.github/workflows/release.yml`), once every check of CI has passed on it:

1. In a pull request: `make release-prepare VERSION=X.Y.Z`. It moves the version in `web/`, the Claude plugin and every
   template in `deploy/` that names a release, and the lines under "Unreleased" in `CHANGELOG.md` under
   `## X.Y.Z - YYYY-MM-DD`. The checks fail when one was left behind.
2. Once it is merged, tag main: `git tag vX.Y.Z origin/main && git push origin vX.Y.Z`.

The workflow publishes the image `ghcr.io/opentodoapp/opentodoread` (`X.Y.Z`, `X.Y`, `stable` and `latest`, amd64 and arm64,
started once on each, with an SBOM and provenance), the server and `otr` for every platform, `compose.yaml` and
the agent skills as `opentodo-read-cli-skill.zip` and `opentodo-read-mcp-skill.zip`, `SHA256SUMS`, each attested, and the GitHub release with its section of `CHANGELOG.md` (`scripts/release-notes.sh`).
It also publishes the Helm chart, the `.deb` and `.rpm`, and the project's own stores (Homebrew, Scoop, Runtipi, Home
Assistant, Unraid); what other stores need after a release is in `deploy/README.md`.
The first release fails at "Anyone can download it" while the package on ghcr.io is private: make it public in the
package's settings, then re-run the job.
