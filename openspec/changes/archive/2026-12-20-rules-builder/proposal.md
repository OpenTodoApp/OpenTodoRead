## Why

The rules page asked for a sentence for the AI and showed a bare form; pixari: "Ha senso che sia un moderno, bello,
comodo sistema di creazione di regole, ma non usare la AI lì". A person should build a rule by hand, see what it would
take before saving it, and change it later.

## What Changes

- The rules page is a builder: words as chips, where (title, text, author, anywhere), source grouped by folder, action
  (mark read, save, label) and a live count with the newest articles it would have taken in the last 30 days.
- Rules can be changed (`PATCH /api/v1/rules/{id}`); a preview needs no saving (`POST /api/v1/rules/preview`).
- Each rule reads as a sentence with its hits; removing asks once more.
- No model on the page. Rules from a sentence stay in the API for agents and scripts.

## Impact

- `internal/store/rules.go` (ChangeRule, PreviewRule), `internal/server/items.go`, `web/src/settings/Rules.tsx`,
  `web/src/ui/SegmentedControl.tsx` (port from OpenTodo), words.
