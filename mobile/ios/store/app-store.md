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
and the widget's last five (titles and sources). Notifications are made on the phone from what the person's own
server answers: no push service is used.

## Export compliance

`ITSAppUsesNonExemptEncryption` is false in the app: it uses only the encryption iOS provides (https).

## Notes for App Review and Beta App Review

Paste into the version's App Review Information → Notes, and into TestFlight → Test Information. Tick "Sign-in
required" and enter the review account, `appreview@open-todo.app`, on the review server https://review-read.open-todo.app
(a real Read on Coolify, not the demo, with the public sources of `review-sources.opml`, the same as the demo). The owner keeps the password
and enters it there, never in this repository.

---

These answer the seven questions Apple asks of a new app (Guideline 2.1, Information Needed; it sent 0.5.0 back with
them). They fit the 4,000 characters of the field. Attach a screen recording made on a physical iPhone, and keep the
answers true when a service, a purchase or the way an account is made changes.

```text
1. RECORDING
It starts from launching the app and shows: connecting to the review server, signing in, the five articles of the day, reading and keeping an article, following a new site, searching, sharing a link from Safari, the widget, and signing out.
Accounts: the developer has no accounts and the app has no sign-up with us. Each person runs their own Read server, which has exactly one account: its owner's. It is made once, when the server is installed, with a code printed in that server's own log. If the app is pointed at a newly installed, empty server, that server's first-run page opens in the app. The account and all its data stay on the person's own server, and are deleted by removing that server's data. We hold nothing to delete. The review server already has its owner, so there is no registration to show.
User-generated content: none is shown between people. A server has one user, and there are no comments, profiles, messages or public posts, so there is nobody to report or block. An owner can share a collection of articles as a private feed address, which is off by default.
Paid features: none.

2. PURPOSE
OpenTodo Read is a reader for the sites, blogs, newsletters and podcasts a person follows. It is for people who follow many sources and feel overwhelmed. It suggests five articles a day, leaves the rest within reach, and keeps what matters in a searchable memory with highlights and notes. It is open source, and the person's data stays on a server they run.

3. HOW TO TRY IT
- On the first screen enter https://review-read.open-todo.app and tap Connect.
- Sign in with the email and password in the Sign-In Information.
- Bottom bar, from left: Today, Listen, Later, Memory, Explore. The round button asks or searches.
- Open an article and tap Keep: it is now in Memory.
- In Explore, open Sources and add a source: type the address of a site to follow it.
- In Safari, tap Share, then Read, to send a link to the app.
- Add the "Your five" widget from the Home Screen.
"Try the demo" on the first screen also works, without an account. It opens a temporary private copy that is deleted after a day. AI answers there are built-in samples.
No sample files are needed.

4. EXTERNAL SERVICES
The app itself talks only to the Read server the person enters. It has no analytics, advertising, crash reporting or third-party SDKs. Links to other sites open in Safari.
The person's server fetches the public feeds and pages they chose to follow.
AI is optional and off until the owner enters their own key in Settings: Anthropic, OpenAI, Google Gemini, or a model they run themselves, such as Ollama. Article text is then sent from their server to the provider they chose. Speech services for listening are optional in the same way. Search by meaning uses a model built into the server.
The owner can also connect their own newsletter mailbox (IMAP) or their own OpenTodo task server. Both are optional.

5. REGIONS
The app works the same in every region. The interface is in English and Italian.

6. REGULATED INDUSTRY OR PROTECTED MATERIAL
The app is not in a regulated industry. It is a feed reader: it bundles no third-party content and shows the public feeds and pages the person chooses, with their source and a link to the original. It does not get around paywalls. The source code is public under AGPL-3.0: https://github.com/OpenTodoApp/OpenTodoRead

7. PURCHASES
There is no In-App Purchase, subscription or paid content, and every feature is free. The iPhone app shows no donation links on the review server or on any current one. On Read servers of version 0.6.0 and earlier, Settings > About has two optional links to support the project, which open in Safari and unlock nothing.
```
