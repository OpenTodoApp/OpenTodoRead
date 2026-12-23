## Why

A page left open keeps running the version it was opened with after the server is updated, and nothing says so. OpenTodo
says "A new version of OpenTodo is ready." with a way to reload.

## What Changes

- An open page asks its server which version of the app it has, when the person comes back to it and every 15 minutes,
  and says when it is newer, with a button to reload.

OpenTodo learns it from its service worker, which checks a signed list of files. Read's worker has no such list and
changes rarely, so the page compares the code it runs with the code the server's page names. This also works where there
is no service worker (http, the iPhone app).

Out of scope: telling that a newer release of Read exists elsewhere. That would ask someone other than the server.

## Impact

- `web/src/update/`, one line in `web/public/sw.js`. No route, no dependency, no request to anyone but the server.
