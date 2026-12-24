# No donation links in the iPhone app

## Why

Apple reviews the iPhone app, and asks what can be bought in it. Settings › About has two links to support the project,
which open in Safari. Apple has refused another free app for such a link (guideline 3.1.1, Apple's forum thread 844046).

## What changes

- Inside the iPhone and iPad app, Settings › About does not show Buy Me a Coffee and GitHub Sponsors. The browser and the
  Android app keep them.
- The notes for App Review answer the seven questions Apple asks of a new app, and say how the account of a new server is
  made and deleted.

## Impact

`web/src/settings/About.tsx`, `web/src/appShell.ts`, `mobile/ios/store/app-store.md`. The page comes from the server, so no
new version of the app is needed.
