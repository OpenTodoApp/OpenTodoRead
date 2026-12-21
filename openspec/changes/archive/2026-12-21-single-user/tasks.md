## 1. Data

- [x] 1.1 Migration 20 with the copy before it (`TestSeveralPeopleBecomeTheOwner`, `TestWhoStays`)
- [x] 1.2 One owner, and no person in the store's functions (`TestOneOwner`, `go test ./internal/store`)

## 2. Server and agents

- [x] 2.1 Routes, policies, MCP and `otr` without people or roles (`go test ./internal/server ./cmd/otr`)
- [x] 2.2 A Read per demo visitor (`TestDemo`, `TestDemoVisitorsAreApart`, `TestDemoIsBounded`, `TestDemoStartsClean`)
- [x] 2.3 The API's description (`make openapi`)

## 3. App

- [x] 3.1 No People section, invite page or role (`npm test` in `web/`, stories, baselines)

## 4. Words

- [x] 4.1 README, SECURITY.md, threat model, docs, skills, changelog (`make specs`, `go test ./skills`)
