## The choice of sources is the one there is

A source has one choice, when its articles are read whole. "As soon as it arrives" now also means "on my devices": who
wants a site whole before opening it is who wants it on a train. A second switch per source would ask the same twice.

## The server says what, the device takes it

`GET /api/v1/offline` lists ids with a version, a hash of what is read (text, title, and for the memory its category,
note and highlights), most wanted first: at most 300 articles and 500 kept things. The app takes what is new or changed
by the ordinary routes, three at a time, so the service worker keeps the very answers the app asks for later. There is
no second format and no database on the device. An index beside them records the versions and the images' sizes; it goes
with them on signing out.

Images are put in a cache of their own, up to 100 MB; past that the texts go on without. On a mobile network or with
data saving, where the browser says so, images wait. What leaves the list stays three days, so that an article read this
morning still opens tonight; what was only opened here goes after 30 days.

Passes run at the start, when the network is back, when something is kept or put off, and every 15 minutes in view, in
one tab at a time.

## Screens

Settings, Sources, one row "Read offline" with its size and a switch: main action, the switch. It is on by
default. At 390 px the switch stays on the label's line, as every switch there.
