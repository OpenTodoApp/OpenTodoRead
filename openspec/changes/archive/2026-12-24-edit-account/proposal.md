## Why

pixari (2026-12-24): the account page shows the name and the email address and lets nobody change them; as in OpenTodo, a
person should also choose an avatar or upload one.

## What Changes

- Settings › Account opens with the person: their picture, name and address, each with a way to change it in a dialog.
- The picture is the initials or one of five drawings in one of OpenTodo's twelve hues, or a photo cropped in the app.
  OpenTodo has the initials and the photo; the drawings are Read's, so that choosing does not need a photo.
- A new address asks for the password, applies at once and ends no sign-in. Read sends no mail, so there is no link to
  confirm it as in OpenTodo; `reset-password` prints the address, so a wrong one locks nobody out.
- No new dependency: the crop is a canvas. The face and the photo are two settings in the database, so backups have them.

Out of scope: API, MCP and `otr` for these (they are the person's, as the password), the demo, an avatar fetched from
elsewhere. Advances PLAN.md's settings.

## Impact

- `internal/server/profile.go`, `cmd/opentodoread/main.go`, `web/src/settings/Account.tsx`, `FaceDialog.tsx`,
  `PhotoCrop.tsx`, `web/src/ui/Face.tsx`, the sidebar's account button.
