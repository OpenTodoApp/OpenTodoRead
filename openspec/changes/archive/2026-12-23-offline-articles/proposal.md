## Why

People want to follow a site and have its articles, whole, where there is no connection (issue 111). Read already takes
the whole article from its page, but keeps it on the server: a device has only the five of today and what was opened
there, without images. The public demo reads no page and does not say so, so most of its articles look like bare links.

## What Changes

- The app copies to the device, whole and with their images: the five, what is put off, what is kept, and the unread of
  the last 30 days of the sources read whole as soon as they arrive. It keeps the copy up to date while Read is open.
- What is put off is read whole from its page ahead, as the five and what is kept already are. A source read whole as
  soon as it arrives is read 30 days back, not 7.
- The settings say how much is on this device, with a switch.
- An article opened without a network is marked read once the server answers. One that is not on the device says so.
- On the demo a cut article says that one's own Read shows it whole, and two sources with whole articles are added.

Out of scope: pages behind a sign-in or a paywall or that need JavaScript, any page that is not from a followed source,
downloading while the app is closed, and other changes made without a network. Advances stage 1 of PLAN.md (a very good
reader, offline).

## Impact

- New route `GET /api/v1/offline`, signed in. No migration, no new dependency, nothing to do when updating.
- Outbound: no new kind of request. More article pages are read ahead, and images are fetched when copied instead of when
  seen, both through `internal/outbound`.
