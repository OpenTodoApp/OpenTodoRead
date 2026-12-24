## Why

A book bought elsewhere, a paper, a report in Markdown: much of what a person reads is a file, and Read could only take pages.

## What Changes

- An EPUB, PDF, Markdown, text or HTML file becomes an article under Later, with everything an article has: search, place, highlights,
  the memory. Its original stays beside it and is given back as it was.
- A PDF is read by a process of its own, which stops when a file made to break it keeps it busy.

Out of scope: showing a PDF's own pages inside Read (the browser opens the original), text in pictures (OCR), and DOCX.

## Impact

`internal/document`, `internal/server/documents.go`, `internal/store/files.go`, `web/src/reader/SavePage.tsx`. Migration 51. Two
dependencies without network calls: `github.com/yuin/goldmark` (MIT) and `github.com/ledongthuc/pdf` (BSD-3-Clause). The most text kept of
an article for search goes from 300,000 characters to 4,000,000, so that a whole novel is found.
