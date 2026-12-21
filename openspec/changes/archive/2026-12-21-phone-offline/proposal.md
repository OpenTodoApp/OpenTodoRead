## Why

Proposal A, "Come OpenTodo", which pixari chose, shares with the other two "Dal telefono": Read installable, readable
without a network (the five and what was opened), and in the phone's share menu. Today Read has a manifest but no
service worker: nothing opens offline, and no app can share a page to it.

## What Changes

- A service worker (`web/public/sw.js`): the page from the network, then its last copy; the hashed assets from the copy;
  the reading answers (status, today, items, memory, sources, labels, watchers, entities) from the network, then the
  last answer. Writes always need the network. Signing out, or any 401, deletes the reading data from the device.
- The five are fetched whole as they are chosen, so they read offline. Without a network a line says the page is the
  copy on the device.
- The manifest's share target opens `/share`: a sheet shows the shared page and offers to follow its site (the preview
  of Add a source), to ask what the person already knows about it (the memory's dossier), or to search what they follow.
- The server serves `/share` as the app's page. No new API: every choice uses one that exists (API, MCP and CLI
  unchanged). The threat model lists the copy on the device.
