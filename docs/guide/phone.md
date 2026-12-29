# Read on your phone

The Read app for Android and iPhone opens your own server, with what only an app can add: Read in the share menu, a widget with your five, and Back that closes an article. For example, share a link from the browser to Read to follow its site.

## Connecting

- On the first screen type your server's address, as you open it in the browser, and choose **Connect**. The app checks that Read answers there.
- **Try the demo** opens the public demo, with sample sources and no account.
- **Contact us** says how to reach the people who make Read. It is also on the sign-in page and in **Settings › About**.
- To use another server, choose **Change server** when the server does not answer, or on Android hold the app's icon.

## A server that asks for a certificate

Some people put a proxy in front of their server that lets in only the devices with a certificate (mutual TLS). When yours asks, the Android app says so and shows **Choose certificate**.

- **On Android** first install the certificate in the phone's settings: search there for "certificate", and choose the one for VPN and apps. Then pick it in the list that Android shows. Read keeps only its name.
- **On iPhone** this comes with a later version of the app, where you will choose your `.p12` file. Until then, install the certificate in the iPhone's Settings and open Read in Safari.
- When the certificate expires, the app says that the server did not accept it, and you choose the new one there.
- **Change server** forgets it.

## Sharing to Read

- In any app choose **Share**, then **Read**. The [share sheet](sources.md) offers to follow the site, to ask what you already know about the page, or to search.

## The widget

- Add **Your five** from the phone's widgets. It shows [your five](five.md), the ones read in a quieter colour, and how many are left. Made taller, it also has where each one is from.
- It asks your server about every hour from 5 in the morning, so the five of the day are there before you open Read. The phone has the last word on when. If your server does not answer, it keeps the five it has, with their day.
- On an iPhone, if your server asks for a certificate, the widget changes only when you open Read.
- A title opens its article in the app. Signing out empties the widget.

## Notifications

- Turn on **Allow notifications** in **Settings › Notifications**, or on a [watcher](watchers.md) or a [source](sources.md). The phone asks you once.
- The app asks your server itself, with nobody in between, so a notification can be late. **On Android** it asks about every 15 minutes, and less often while the phone is at rest. **On iPhone** iOS decides when, from how often you open Read: it can be hours. Opening Read asks at once.
- To be told within minutes, allow Read in the phone's browser instead: the maker of the browser then carries each notification, encrypted.
- If nothing comes on Android, some phones stop the apps you have not opened for a while: in the phone's settings, let Read run in the background.

## Zoom

- In the app, and with Read on the home screen, two fingers do not enlarge the page. To have it, turn on **Zoom with two fingers** in **Settings › Appearance**, on that phone. In a browser it is on until you turn it off.
- To read with larger text, choose **Aa** in an article. **Pages**, there too, turns it a page at a time with a swipe or a tap.

## What the app keeps

Only the server's address, the widget's five, the certificate you chose, and a key with which the app asks for the five and for what to notify: it opens nothing else, and stops working when you sign out. It is all on the phone. Nothing goes to anyone but your server.
