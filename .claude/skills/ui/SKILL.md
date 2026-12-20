---
name: ui
description: The loop for any change a person sees in Read's web app (web/src/reader, web/src/settings, web/src/ui, index.css, words): read the rules, look at OpenTodo's code for the same thing, run the app with data, look at the screens at 1280 and 390 px in light and dark, get an independent review, and run the UI gates. Use it when designing, building, fixing or reviewing a screen, and when asked to run, screenshot or judge the interface.
---

# The UI loop

The bar: as good as OpenTodo, which aims at Linear and Apple Notes. Simple purpose, simple design. Cut taglines, helper
text and secondary labels; if a screen needs them to make sense, fix the layout. Read is a system to fetch, analyse and
organise, and to read: the screens show that, not only a pretty page.

## 1. Know the rules, and copy OpenTodo

- `docs/design-system.md`: tokens, primitives, the frame (sidebar), the reader, the edition, the settings, the gates.
- The OpenSpec spec of the screen (`openspec/specs/<capability>/spec.md`) is its behaviour contract.
- For anything OpenTodo already has (a sidebar, settings, a dialog, a row, an empty state), read its code
  (`web/src/ui/`, `web/src/ui/patterns/`, `web/src/app/` in OpenTodo) and port it into `web/src/ui/`. Never redraw it
  by eye.
- Import primitives from `web/src/ui` (the barrel); a screen never hand-makes a button, field, switch or row.

## 2. Propose before you build

A new screen or pattern, or a new layout for one, is drawn first:

1. Each alternative is a story in `web/src/proposals/<change>.stories.tsx` (title `Proposals/<change>`), with primitives
   and the fixture data of `api-fixtures.ts`.
2. `make proposal-shots NAME=<change>` writes them at 1280 and 390 px, light and dark, to `shots/proposals/<change>/`.
   Look at each, fix what breaks a rule, and show them to the maintainer, one option per story. Wait for the choice.
3. Record the choice in `docs/design-system.md`. A small fix (a label, an alignment) skips this: before and after shots
   are enough.

## 3. See it

- `make run` serves the built app on http://localhost:8080 with its data in `.data/`. After a code change, rebuild:
  it serves the embedded build.
- Take shots with Playwright (preinstalled in a cloud session) at 1280 and 390 px, light and dark, before and after.
  Look at every image. Check: one column edge, one title size, nothing between header and list, no truncation that
  hides meaning, no second scroller, contrast in dark, tap targets of 44 px on a phone.
- For one component, `make storybook` (port 6006) is faster.

## 4. Get an independent review

Spawn the `ui-reviewer` agent with the after shots (and before), the screens' names and one sentence of intent. Not the
diff, not your reasoning. Fix what it finds and look again.

## 5. Gates

- A new or changed piece has its story; `cd web && npm test` runs the token lint.
- `make check` before the pull request. CI also runs axe on every story and the visual regression; a story whose look
  changed on purpose needs new baselines (`make ui-baselines`, Docker; in a cloud session CI writes them).
- In the pull request: the shots of each changed screen at 1280 and 390, light and dark.
