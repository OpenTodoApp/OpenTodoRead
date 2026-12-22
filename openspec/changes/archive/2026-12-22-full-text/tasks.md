## 1. Server

- [x] 1.1 `content.Article` and `content.Cut`, with tests on whole pages, cut texts and hostile HTML
- [x] 1.2 Migration 25 and `internal/store/pages.go`; index, vectors and kept copy follow the text (store tests)
- [x] 1.3 Reading a page: routes, summary, background job, the source's choice (server tests)

## 2. Every way

- [x] 2.1 MCP `read_article`, `full_text`, `change_sources`; `otr read`, `otr sources -pages`; skills (parity test)
- [x] 2.2 OpenAPI recorded, threat model, changelog, docs

## 3. App

- [x] 3.1 The article reads the rest by itself and says where the text is from (tests, stories)
- [x] 3.2 The choice in a source's card and for many sources
- [x] 3.3 Looked at at 390 and 1280 px, light and dark
