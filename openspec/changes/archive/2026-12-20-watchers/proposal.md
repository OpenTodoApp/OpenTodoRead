# Watchers

## Why

Stage 4 of PLAN.md names watchers ("osservatori"): a standing question with a notification. "Tell me when someone
writes about sqlite-vec 1.0." Read is a system to fetch, analyse and organise; a watcher is how it keeps looking for a
person while they do something else. It works without AI.

## What Changes

- A person keeps watchers: a name, the words to look for (as search finds them) and, or instead, one entity (a person,
  organisation, place or topic).
- Each watcher counts the articles that match and arrived since the person last looked at it, and lists them.
- A watcher may notify an address the person gives (a webhook: ntfy, a chat bot, a script) with the new matches, at most
  every few minutes. Not on the public demo.
- REST API (`/api/v1/watchers`), MCP tools (`list_watchers`, `watch`, `watcher_news`) and `otr watch`.
- The screens come next: proposals in the workbench for the maintainer to choose; this change builds the server and the
  ports.

Out of scope: watching a web page for changes ("when the prices page of X changes"; stage 5, sites without feeds), push
notifications to the app, and watchers an AI writes.

## Capabilities

### New Capabilities

- `watchers`: standing questions over what arrives, and their notifications.

## Impact

Migration 9 adds a `watchers` table. New routes, MCP tools and a CLI command; a background pass that notifies. No new
dependency.
