## Why

What a person meets outside their sources could only be kept for good. Most of it they want to read first, and decide then
(issue 171). A page behind a sign-in, or made by a script, could not come in at all.

## What Changes

- Any web page can be put in Later, by its address or as a browser shows it: an article of one source, made with the first page.
- A browser extension sends the page as it is seen, and highlights the words selected.

Out of scope: templates, screenshots, several inboxes (a collection does that), and sending to OpenTodo from the extension, which an
article already does. Files come next. Advances the inputs of PLAN.md.

## Impact

`internal/server/save.go`, `internal/store/savedpages.go`, `extension/`, `web/src/reader/SavePage.tsx`, one file more in the release.
No migration and no new dependency.
