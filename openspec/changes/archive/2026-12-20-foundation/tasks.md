## 1. Server

- [x] 1.1 Settings from `OTR_` variables, every wrong one named (`go test ./cmd/...`)
- [x] 1.2 SQLite store with migrations, refuses a newer database (`go test ./internal/store`)
- [x] 1.3 Routes with policies, security headers, origin check, status and health (`go test ./internal/server`)

## 2. App

- [x] 2.1 Name, empty state, version and demo banner, English and Italian (`npm test`)
- [x] 2.2 OpenTodo's colours, light and dark; looked at at 390 and 1280 px

## 3. Delivery

- [x] 3.1 Image runs read-only and unprivileged (`scripts/check-image.sh`)
- [x] 3.2 `compose.yaml`, `coolify.yaml`, demo through `OTR_DEMO=true` (docs/coolify.md)
- [x] 3.3 CI: title, web, server, image, specs (`.github/workflows/ci.yml`)
- [ ] 3.4 demo-read.open-todo.app answers (needs DNS and the Coolify resource)
