## Why

Issue #171: what one comes across is also a Word document, a picture, or some words copied from somewhere, and it should be as easy to
bring them to Read as an address is.

## What Changes

- Word documents (.docx) and pictures (PNG, JPEG, GIF, WebP) are articles, as books and PDFs are.
- In the app, a text or a picture is pasted, and files are dropped, anywhere; what is saved can go in a collection at once.

## Impact

- `internal/document/docx.go`, `web/src/reader/SavePage.tsx`, `useBrought.ts`, `pasted.ts`. No migration, no dependency.
- Left out: templates for the extension, one extension for OpenTodo and Read, words read out of pictures (OCR), and feeds without an
  address: Later and collections are those.
