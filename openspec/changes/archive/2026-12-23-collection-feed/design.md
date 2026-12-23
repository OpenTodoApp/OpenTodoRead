## The address

`/feed/<id><signature>`: 128 random bits, then 128 bits of HMAC-SHA256 of them with `share_key`, a key of its own in
`<data>/secrets/server.json`. The database holds only the random half, so a copy of it alone opens no feed, as with every
other secret, and the person can still be shown the address again. A new address is a new id. The signature is checked
in constant time before the database is asked.

A wrong, ended or made-up address answers the same 404. The answers carry `X-Robots-Tag: noindex`, and
`Cache-Control: private, no-cache`, so that an address that ended is not served from a cache on the way; an `ETag` keeps
an unchanged feed to a 304. An address asks at most 60 times a minute from one network. The log has the route, not the
address.

## Excerpt or whole

A feed of others' whole articles is a copy of their work at an address anyone may be given. The default is what a link
in a newsletter would show: title, source, author and at most 200 characters. Whole articles stay possible, because the
most common reader of the feed is the same person's other device, and the dialog says that it is for one's own use.
Whole articles load their images from where they are: Read's image route needs a sign-in, and must.

## What the AI or a rule adds

What enters the collection enters the feed, whoever put it there: that is what sharing a collection means, and the
dialog says so. Sharing a temporary collection makes it the person's. A shared collection stays in the sidebar when it is empty, so
that it can always be turned off.

## The screen

A button with the share icon (the feed icon means what comes in: Sources) in the collection's header, in the accent colour while shared, opens a dialog like a watcher's: a switch, then
the address with "Copy", what it carries, and "New address". Its main action is the switch. At 390 px it is the same
dialog, with the address on its own line. A new address asks first; turning the switch off does not, because whoever
shared something by mistake must be able to end it at once.
