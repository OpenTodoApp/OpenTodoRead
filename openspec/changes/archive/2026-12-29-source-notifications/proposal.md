## Why

Read notifies only what a watcher finds, and only through a browser. A person who follows a blog or a podcast and wants
to know of every new article has to make up words for it, and the apps from the stores cannot be notified at all.

## What Changes

- A source can notify: each new article of it is a notification on the devices the person allowed, which opens it. It is
  off until turned on, from the source's list, its card on the Sources page or Settings › Notifications.
- The phone apps are devices too. With no server of the project in the middle, the app asks the person's own server in the
  background, with the key its widget already has, and shows what is new itself.
- `change_sources`, `otr sources ID -notify on|off` and `POST /api/v1/sources/bulk` turn a source's notifications on and off.

## Impact

- Migration 64 (`subscriptions.notify`, `push_devices.app`, `notices`), `internal/server/push.go`, `internal/server/widget.go`,
  `web/src/notify`, `web/public/sw.js`, `mobile/android`, `mobile/ios`, threat model, guide.
- Left out: a relay that would notify the phone apps at once. It is a server of the project, which the owner decides on.
