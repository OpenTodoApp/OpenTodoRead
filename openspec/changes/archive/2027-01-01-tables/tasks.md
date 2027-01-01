## 1. Server

- [x] 1.1 Tables, cards and links in the store, and the migration: `go test ./internal/server -run Table`
- [x] 1.2 Free places, groups and order: `go test ./internal/tabletop`
- [x] 1.3 Routes, `otr table` and the MCP tools, each signed in, in the parity test and the recorded OpenAPI

## 2. App

- [x] 2.1 The space, with mouse, finger and keyboard: `web/src/tables/Tables.test.tsx`
- [x] 2.2 Saving, undoing, trying again, a text changed elsewhere: `useTable.test.ts`
- [x] 2.3 The list and the text on a phone: `Tables.test.tsx`, stories at both widths
- [x] 2.4 Put on a table, from a collection, an article, a highlight and a selection

## 3. Around it

- [x] 3.1 Guide in English and Italian: `npx vitest run src/help`
- [x] 3.2 Stories pass axe and have baselines; looked at on phone and desktop, light and dark
- [x] 3.3 Design system, packages, changelog
