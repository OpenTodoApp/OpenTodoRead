## Web Push, as OpenTodo does it

`internal/push` is OpenTodo's encryption (RFC 8291) and signature (VAPID, RFC 8292) on the standard library. The signing
key is a random key of its own, `push_key`, in `<data>/secrets/server.json`, like the hook key, so a backup carries it.
Requests go through `internal/outbound`. The contact that VAPID asks for is the project's address, not the
owner's: the push service need not learn whose server it is beyond its network address.

What a push service sees: which device, when, from which server, and the message's size. What it cannot see: the
watcher's name and the article, which only the browser can decrypt.

## A device is a sign-in

A device is kept with the session that allowed it, and goes with it: signing out, a changed password or a sign-in not used
for 90 days ends its notifications, with nothing else to remember. A token cannot allow a device: the browser does,
when a person says yes to it. An agent may turn a watcher's notifications on, because they reach only those devices,
unlike an address, which can be anyone's.

A push service that answers 404 or 410 says the browser is gone: the device is removed. Any other failure is written on
the device and shown in the settings. A notification that fails is not sent again, as with an address: the articles stay
counted as new in the sidebar.

## One notification

The pass that tells addresses also notifies: at most every 5 minutes for each watcher. The message has the newest find
and how many more are new since the person last looked, and takes the place of the watcher's previous one, on the
device (`tag`) and at the push service (`Topic`), without sounding again while that one is still there. What the person has
already seen in Read is not notified; opening the watcher takes its notification away.

## The screens

The watcher's dialog has a checkbox, "Notify my devices"; ticking it asks the browser at once, because browsers let a
page ask only on a touch. Settings › Notifications is made of the usual sections: this device (a switch and a test), the
watchers (a switch each), the other devices (remove). Its one main action is this device's switch. At 390 and 1280 px it
is a settings page like the others. Where this browser cannot, the reason takes the switch's line: an iPhone needs
Read on its home screen, a page without https cannot, the apps from the stores do not.
