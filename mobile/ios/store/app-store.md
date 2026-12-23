# App Store listing, privacy and review notes

Paste into App Store Connect. Screenshots come from the app on an iPhone (the five, an article, the memory, the
widget), never drawn.

## Listing

- Name: `OpenTodo Read`. Subtitle: `Everything you follow, in five`.
- Category: News (secondary: Productivity).
- Keywords: `rss,reader,feeds,self-hosted,open source,newsletters,read later,privacy,news,highlights`
- Support URL: https://read.open-todo.app. Privacy Policy URL: https://read.open-todo.app/privacy
- Description: the English and Italian texts of `mobile/android/store/listing.md` ("Home Screen" for the widget).
- Age rating: no objectionable content; "Unrestricted Web Access": No (only the person's server opens in the app,
  other sites open in Safari).

## App Privacy

**Data Not Collected.** The app talks only to the Read server the person enters, which they run. No analytics, no
crash reporting, no advertising, no third-party code. On the phone: the server's address, the web view's storage
and the widget's last five (titles and sources).

## Export compliance

`ITSAppUsesNonExemptEncryption` is false in the app: it uses only the encryption iOS provides (https).

## Notes for App Review and Beta App Review

Paste into the version's App Review Information → Notes, and into TestFlight → Test Information. Tick "Sign-in
required" and enter the review account, `appreview@open-todo.app`, on the review server https://review-read.open-todo.app
(a real Read on Coolify, not the demo, with the public sources of `review-sources.opml`, the same as the demo). The owner keeps the password
and enters it there, never in this repository.

---

OpenTodo Read is the app for Read, an open-source reader that people run on their own server. The first screen asks
for the server's address.

For review, enter https://review-read.open-todo.app as the server on the first screen, then sign in with the account
above. It is a real Read server with public sources. "Try the demo" on the same screen also works without an account;
there, AI answers come from a built-in sample and a source you add is not fetched.

What the app adds to the web page:
- A share extension: share a link from Safari or any app to Read, and Read opens on a sheet to follow that site, ask
  what you already know about it, or search.
- A widget, "Your five", in three sizes: today's five articles and how many are left; a title opens the article.
- The swipe from the left edge goes back (it closes an open article).
- Links to other sites open in Safari; the app stays on the person's own server.

The app collects no data and contacts nothing but the server the person enters. Accounts live on each person's own
server; the app creates none, so there is no account to delete in the app.
