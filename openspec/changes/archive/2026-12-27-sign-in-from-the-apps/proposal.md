## Why

A server that signs in with its owner's provider alone could not be used from the phone apps, which said to use the browser
(issue 168). Providers refuse to sign people in inside an app's web view, and passkeys are in the browser.

## What Changes

- The apps open the provider in the system's browser and come back signed in, as OpenTodo's do: a Custom Tab on Android,
  Safari's sheet on the iPhone.
- The server hands the sign-in over: `GET /api/v1/oidc/start` takes the app's challenge and state, a page asks the person,
  `POST /api/v1/oidc/confirm` sends a code to `opentodoread://sso`, and `POST /api/v1/oidc/app` exchanges it for a session.
- The apps say in the user agent that they can (`SignIn/1`); older ones are told to update.

Not here: connecting a provider from an app; the certificate a server asks of the phone in Safari's sheet, which cannot use
the one kept in the iPhone app.

## Impact

- `internal/oidc/handoff.go`, `internal/server/oidc_app.go`, `web/src/signin.ts`, `mobile/`, the guide, install guide,
  SECURITY.md, the threat model. No new dependency, permission or variable.
