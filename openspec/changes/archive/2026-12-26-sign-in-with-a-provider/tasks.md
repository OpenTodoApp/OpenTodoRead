## 1. Signing in with a provider

- [x] 1.1 `internal/oidc`: discovery, code exchange, token verification, state (`internal/oidc/oidc_test.go`, a fuzz test)
- [x] 1.2 The variables (`TestSettingsProvider`) and the client that asks the provider (`TestSignInFollowsNoRedirect`)
- [x] 1.3 Connecting, signing in, disconnecting, the provider alone (`internal/server/oidc_test.go`)
- [x] 1.4 `reset-password` disconnects (`TestResetPassword`)
- [x] 1.5 The sign-in page and the account's settings (`Gate.test.tsx`, `Account.test.tsx`)
- [x] 1.6 README, install guide, the guide's page on the account, SECURITY.md, threat model, changelog
