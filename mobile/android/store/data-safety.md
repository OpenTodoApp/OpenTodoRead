# Data safety and review answers (Google Play)

Kept next to the code, so a change to what the app does changes them in the same pull request.

## Data safety

- **Does the app collect or share any of the required user data types?** No. The app talks only to the Read server
  the person enters on the first screen, which they run. Nothing is sent to the developer or to any third party.
- **Third-party SDKs:** none; AndroidX only (androidx.activity, androidx.webkit).
- **Analytics, crash reporting, advertising:** none.
- **Data stored on the device:** the server's address, the web app's own storage and offline copy, and the widget's
  last five (titles and sources), and the number of the last notification. In app-private storage, excluded from backup, emptied on sign-out and on "Change
  server".
- **Encrypted in transit?** Yes, https; plain http only for addresses on the local network, after a warning.
- **Deletion:** the data lives on the person's own server; "Change server" or uninstalling removes what the app kept.

| Permission | Why |
| --- | --- |
| `INTERNET`, `ACCESS_NETWORK_STATE` | load Read from the person's server, and ask it for news only with a network |
| `POST_NOTIFICATIONS` | notify new articles, asked for only when the person turns notifications on |
| `RECEIVE_BOOT_COMPLETED` | go on asking the server for what to notify after the phone restarts |

## App access

The app needs a Read server. Reviewers use the review server https://review-read.open-todo.app (a real Read on
Coolify, not the demo, with the public sources of `review-sources.opml`), as for the iPhone app. In App content → App
access choose "All or some functionality is restricted" → Add instructions: name "Review server", username
`appreview@open-todo.app`, and the password, which the owner keeps and types there, never in this repository. Paste
into "Any other information required to access your app":

> OpenTodo Read is a client for a self-hosted Read server; each server has one account, its owner's. On the first
> screen enter https://review-read.open-todo.app, tap Connect, and sign in with the username and password above. The
> bottom bar, from left: Today, Listen, Later, Memory, Explore; the round button asks or searches. Open an article and
> tap Keep: it is now in Memory. Explore → Sources adds a site to follow. Share a link from Chrome to Read to see the
> share sheet. The widget: long-press the home screen → Widgets → Read, after opening the app once. "Try the demo" on
> the first screen also works without an account: a temporary private copy, deleted after a day.

## Content rating

Category "All other app types"; no violence, sexuality, language, substances, gambling; users do not interact with
each other; no location shared; no purchases; not a browser (other sites open in the browser). Expected: Everyone /
PEGI 3. Target audience: 18 and over.
Ads: none.

## News declaration

Read is an aggregator: it shows the feeds the person chose on their own server and publishes no news of its own. Contact
link: https://read.open-todo.app/contact/. In the app the contacts are on the sign-in page and in Settings › About ›
Contact us, both served by the server, and on the app's first screen. Every article shows its source, and its author when
the feed names one.
