## Why

A watcher looks for what matters to a person, but to be told when it finds something they need a web address that
receives the call, such as a bot or ntfy (issue 127). Most people have none, so they find out only when they open Read.

## What Changes

- A watcher can notify the devices the person allowed, with the browser's own notifications (Web Push). It is off until
  they turn it on for that watcher, and each device is allowed on its own.
- Finds of a watcher that come close together make one notification; touching it opens what the watcher found.
- Read says, where notifications are turned on, that they pass through the browser maker's service, and what it sees.
- A page of the settings, Notifications: this device, the watchers that notify, the other devices.
- A watcher that begins to tell (an address or devices) tells only what it finds from then on. Until now an address added
  to an old watcher was sent up to 20 old articles.
- Changing a watcher over the API keeps what the request does not name.
- The same on the API, MCP and `otr watch`.

Out of scope: a notification for every article, for the five of today or for a source; notifications inside the apps from
the stores, which would need a relay server run by the project (pixari: there will be none); quiet hours, which every
phone has. The address to tell stays as it is. It advances "useful without AI" and "it ends" of PLAN.md: only what the
person asked to be told of reaches them.

## Impact

- `GET /api/v1/push`, `PUT /api/v1/push/device`, `DELETE /api/v1/push/devices/{id}`, `POST /api/v1/push/test`, all closed on
  the public demo; `notify` on a watcher.
- The MCP tool `change_watcher`; `notify` in `watch` and `list_watchers`; `otr watch ID -notify on|off` and
  `otr watch -devices`.
- A migration: which watchers notify, and the devices.
- A new kind of outbound request, only after a person allows a device: to the push service that device's browser named.
- No dependency: the encryption is OpenTodo's, on Go's standard library.
