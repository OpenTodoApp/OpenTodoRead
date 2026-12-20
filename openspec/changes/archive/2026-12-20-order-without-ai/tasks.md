## 1. Server

- [x] 1.1 FTS5 index, plain text of articles, migration 3 (`go test ./internal/store`)
- [x] 1.2 Search with quoted words and a prefix (`TestSearchRulesAndSuggestions`)
- [x] 1.3 Labels, rules on arrival and on creation, hit counts (`TestSearchRulesAndSuggestions`)
- [x] 1.4 Proposed rules from skipped articles, declining (`TestSearchRulesAndSuggestions`)

## 2. App

- [x] 2.1 Search box, `/` to search (`npm test`)
- [x] 2.2 Labels in the menu, on articles and in the list
- [x] 2.3 Proposed rule above the list; rules in Settings; looked at at 390 and 1280 px, light and dark

## 3. Later

- [ ] 3.1 Saved views (a search, a label or a folder kept in the menu)
- [ ] 3.2 Rules in plain language (stage 3)
