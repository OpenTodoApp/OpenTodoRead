# OpenTodo's design system in Read

## Why

Read follows OpenTodo in look, but it had its own colour names, four components and no workbench. The maintainer
asked for a design system like OpenTodo's and found the interface "beautiful but not wonderful" (2026-12-20).

## What Changes

- OpenTodo's tokens, copied: OKLCH colours in `--ot-*` properties, light and dark, mapped to the same utilities
  (`bg-canvas`, `bg-surface`, `text-muted`, `border-input`, `rounded-card`, the type steps, radii, shadows, motion).
  Every screen moves to them; no layout changes in this change.
- Primitives in `web/src/ui`: Button (primary, secondary, ghost, link, danger), Field, Chip with palette hues, Kbd,
  Problem, Icon with a Lucide subset (ISC).
- The workbench: Storybook (dev only, no telemetry) with foundations, primitives and proposals, an accessibility check
  per story, and `make proposal-shots`.
- Checks: no raw colour or palette class in screens, the two dark blocks identical, nothing of the workbench in the app.
- Proposals for the reader's look: `Proposals/reader-look`, stories A · Precisione, B · Edizione, C · Quiete. The
  maintainer chooses one; it is built in a change of its own.

## Capabilities

### New Capabilities

- `design-system`: tokens, primitives, workbench and proposals.

## Impact

Dev dependencies: `storybook`, `@storybook/react-vite`, `@storybook/addon-a11y` 10.6.10 (MIT, as in OpenTodo; about
80 MB in node_modules, nothing in the app or the image). No server change.
