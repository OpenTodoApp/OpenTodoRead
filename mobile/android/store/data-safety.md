# Data safety and review answers (Google Play)

Kept next to the code, so a change to what the app does changes them in the same pull request.

## Data safety

- **Does the app collect or share any of the required user data types?** No. The app talks only to the Read server
  the person enters on the first screen, which they run. Nothing is sent to the developer or to any third party.
- **Third-party SDKs:** none; AndroidX only (androidx.activity, androidx.webkit).
- **Analytics, crash reporting, advertising:** none.
- **Data stored on the device:** the server's address, the web app's own storage and offline copy, and the widget's
  last five (titles and sources). In app-private storage, excluded from backup, emptied on sign-out and on "Change
  server".
- **Encrypted in transit?** Yes, https; plain http only for addresses on the local network, after a warning.
- **Deletion:** the data lives on the person's own server; "Change server" or uninstalling removes what the app kept.

| Permission | Why |
| --- | --- |
| `INTERNET` | load Read from the person's server |

## App access

The app needs a Read server. Reviewers use the public demo, which needs no account. Paste into App content → App
access → All or some functionality is restricted → Add instructions:

> OpenTodo Read is a client for a self-hosted server. For review, tap "Try the demo" on the first screen: it opens
> the public demo server (demo-read.open-todo.app) with sample sources and no account. Every feature is there: the
> five of today, an article, Keep, the memory, Sources. Share a link from Chrome to Read to see the share sheet. The
> widget: long-press the home screen → Widgets → Read, after opening the app once.

## Content rating

Category "All other app types"; no violence, sexuality, language, substances, gambling; users do not interact with
each other; no location shared; no purchases; not a browser (other sites open in the browser). Expected: Everyone /
PEGI 3. Target audience: 18 and over. If the Console asks for the News declaration: Read shows the feeds the person chose on their own server and publishes no news of its own.
Ads: none.
