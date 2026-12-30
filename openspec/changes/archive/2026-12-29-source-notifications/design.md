## A source that notifies

A watcher makes one notification of what it found; a source makes one for each article, because that is what was asked
for. More than 3 new articles in one pass are one notification that opens the source, so that a feed that moves, or comes
back after a week, is not forty of them. There is no pause between two: a source is fetched every 15 minutes at most.

What the person would not see in the list is not notified: an article that a rule marked read, or a muted subject. A rule
that asks the AI answers later than the notification, which does not wait for it. Turning notifications on starts from
that moment; a source followed a second ago, not yet fetched, starts after its first fetch (`notify_from` is -1 until then).

The same article found by a watcher and brought by a source that notifies makes two notifications: the watcher's may stand
for several articles, so neither can take the other's place.

## The phone apps, without a server of ours

Apple and Google wake a closed app only for whoever holds the app's own push key, so each person's server cannot: a
relay of the project would have to. Web Push does not reach a web view either. So the app asks:

- Android: a `JobScheduler` job every 15 minutes, the shortest the system allows, kept after a restart. A phone at rest
  puts it off.
- iPhone: a background app refresh, asked for every 15 minutes. iOS decides when, by how often the app is opened: it
  can be hours. The app also asks when it is opened.

Both say so where notifications are turned on. For notifications at once, the browser (on an iPhone, Read on the Home
Screen) is still the way, and the guide says it.

UnifiedPush would bring them at once on Android, with an app of a third party that few people have: left out for now.

## What the app asks

`GET /api/v1/widget/news?after=N`, with the widget's key: that key is already on the phone, ends with the sign-in and opens
nothing else. It answers only when that sign-in allowed the app as a device, so a widget's key alone reads nothing more
than before. What is told to browsers is written in `notices` when an app is allowed, and kept a day; the answer has those
after N that the person has not seen since, and the number to ask from the next time. The number is the phone's, so an
answer that is lost is asked for again.

The app is a row of `push_devices` like the browsers, tied to the sign-in, so it is in the settings of every device and
is removed there. An app that was removed is told so, and stops asking.

## The bridge

The page asks `{kind: 'notify', want}`: `state`, `ask` (the system's permission), `on`, `off`, `test`, `seen` (with `tag`). The app
answers with the event `read-notify` on the page's window. The apps that know it say `Notify/1` in their user agent; in one
that does not, the page says to update it.

A test in the app asks the server with the app's key first, so it tries the way that a real one takes.
