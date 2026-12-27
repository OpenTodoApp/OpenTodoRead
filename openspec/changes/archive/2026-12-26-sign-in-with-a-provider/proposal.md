## Why

People who run Authentik, Keycloak, Authelia or Pocket ID sign in to everything there, with its second factor and passkeys.
OpenTodo does (`OPENTODO_OIDC_*`); Read has a password of its own, and no second factor (issue 168).

## What Changes

- `OTR_OIDC_ISSUER`, `OTR_OIDC_CLIENT_ID`, `OTR_OIDC_CLIENT_SECRET`, `OTR_OIDC_DISPLAY_NAME`: a provider, named as
  OpenTodo names it. All optional; with them the server needs `OTR_PUBLIC_URL`.
- The owner connects their identity in Settings › Account, with their password. From then on **Sign in with …** is on the
  sign-in page, and that identity alone comes in.
- `OTR_OIDC_SSO_ONLY=true` refuses the password while an identity is connected.
- `opentodoread reset-password` also disconnects the identity: one command gets the owner back in, whatever broke.

Not here: the phone apps (next change: until then they say to use the browser), making the account without a password,
signing out of the provider, settings for the provider in the app, more than one identity.

## Impact

- `internal/oidc` (OpenTodo's, with the standard library alone, without what several accounts need), `internal/server`,
  `internal/store`, `internal/outbound`, `cmd`, the sign-in page, the account's settings, README, install guide, the guide,
  SECURITY.md, the threat model. No new dependency, no migration. Without the variables nothing changes.
