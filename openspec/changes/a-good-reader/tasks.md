## 1. Server

- [x] 1.1 Accounts, sessions, invites, setup code, rate limit (`go test ./internal/server -run TestReader`)
- [x] 1.2 Outbound client refusing private addresses (`go test ./internal/outbound`, `TestPrivateAddressesAreRefused`)
- [x] 1.3 RSS, Atom, JSON Feed and discovery (`go test ./internal/feed`)
- [x] 1.4 Sanitiser and signed images (`go test ./internal/content`)
- [x] 1.5 Polite fetching with backoff (`go test ./internal/fetch`)
- [x] 1.6 OPML in and out (`go test ./internal/opml`, `TestReader`)
- [x] 1.7 Demo sandboxes and what they may not do (`TestDemo`)

## 2. App

- [x] 2.1 Setup, sign-in, join and demo screens (`npm test`)
- [x] 2.2 Reader: sources, list, article, keyboard; looked at at 390 and 1280 px, light and dark
- [x] 2.3 Settings: people and invites, OPML, password, sign out

## 3. Later

- [ ] 3.1 Offline reading of saved articles (Dexie)
- [ ] 3.2 A browser test that adds a source and reads it, in CI
