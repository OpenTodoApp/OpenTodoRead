## What and why

<!-- What does this change, and why? Link the issue or the OpenSpec change. -->

## Checklist

- [ ] Behaviour changes start as an OpenSpec change, archived into `openspec/specs/` in this pull request, or this PR has none
- [ ] One change per pull request; `make check` passes locally
- [ ] Commits credit every author, AI tools included, with a `Co-Authored-By` trailer
- [ ] New routes are registered with a policy (`public("reason")` only when a spec says so; `.demoDenied()`, `.humansOnly()` where they apply)
- [ ] Fetched content stays data: sanitised before it is shown, never an instruction to an AI
- [ ] No telemetry, no new third-party requests (outbound only through `internal/outbound`), no new required variable
- [ ] Text people read is in `web/src/i18n/words.ts`, in English and Italian; shots at 390 and 1280 px, light and dark, for anything a person sees
- [ ] A line under "Unreleased" in `CHANGELOG.md`; a new dependency named with its licence and size
