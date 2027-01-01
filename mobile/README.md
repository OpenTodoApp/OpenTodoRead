# Read on a phone

The web app is the engine. The phone apps are thin shells around the person's own Read server, as in OpenTodo
(`mobile/` there): they hold no reading logic, only what a browser tab can't do.

## The bridge, version 1

The page tells the app what only an app can show (`web/src/appShell.ts`), as JSON `{v: 1, kind, …}`:

| kind | data | the app |
| --- | --- | --- |
| `today` | `picks: [{id, title, source, minutes?, read}]` | keeps them for the home-screen widget "Your five" |
| `signed-out` | | empties the widget, ends the notifications |
| `server` | | goes back to its first page, to choose another server |
| `voice` | `want: voices, say or stop`; to say: `id, text, voice, rate` | iPhone: reads aloud (below) |
| `notify` | `want: state, ask, on, off, test or seen`, `tag?` | turns its notifications on and off (below) |

Android listens as `window.ReadApp` (a web message listener for the saved origin, main frame only); iOS as the
`readApp` script message handler (same rule). A widget row opens `/?item=ID` in the app.

## Notifications

No push service reaches a web view, and one of the stores' would need a server of ours in the middle. So the app asks the
person's own server, in the background, with the widget's key: `GET /api/v1/widget/news?after=N` gives what is new after the
last it had, and `on: false` once the person removed the phone. `News` on both; it is off until the person turns it on.

- Android: a job about every 15 minutes with a network, later while the phone is at rest; it survives a restart.
- iPhone: a background refresh, not before 15 minutes; iOS decides when, and it can be hours. Also when Read is opened.

An app that can says `Notify/1` in the user agent. The page (`web/src/notify/app.ts`) asks with `notify`, and the app answers
with an event on the window, `read-notify`, whose `detail` is one word:

| want | answer |
| --- | --- |
| `state` | `on`, `off`, or `denied` when the phone's settings say no |
| `ask` | the phone's own question: `granted` or `denied` |
| `on` | `on`, from now, once the server answered; else `failed` |
| `test` | asks the server and shows a notification: `shown`, `denied` or `failed` |
| `off`, `seen` | none; `seen` takes away the notification with that `tag` |

An app that knows `server` says `Server/1` in the user agent: the demo and the sign-in page then have a button for it.

## The voice

WebKit speaks in a sound session of its own, which an iPhone's silent switch silences. So the iPhone app reads aloud itself
(`Voice.swift`), in the session of what is listened to, as an episode. It says `Voice/1` in the user agent, and
`web/src/player/appVoice.ts` puts it in the place of the browser's voice. It answers with the event `read-voice`, whose
`detail` is `{voices: [{uri, name, lang, default}]}` or `{id, said: start, word, end or cancel, at}`.

## Signing in with the owner's provider

`SystemSignIn` on both. The apps say `SignIn/1` in the user agent, so the page shows the button. They take up its address,
`/api/v1/oidc/start`, and open it in the system's browser (a Custom Tab in one named browser; an
`ASWebAuthenticationSession`) with a challenge and a state. The server answers on `opentodoread://sso?code=…&state=…`; the
page in the web view exchanges the code, with the verifier, for the session. The rules both follow are in
`mobile/android/app/src/test/resources/sign-in/system.json`, which the tests of both read. Safari's sheet cannot use the
certificate kept in the iPhone app: a server that asks for one needs it installed on the iPhone too.

## Android (`mobile/android`)

Kotlin, platform APIs and AndroidX only (androidx.activity for Back, androidx.webkit for the bridge), no third-party
libraries. minSdk 26, targetSdk 36. Application id `app.opentodo.read` (debug builds `app.opentodo.read.debug`).

- First start: the address of the Read server, checked with `GET /api/v1/status`, saved on the device; or "Try the
  demo" (demo-read.open-todo.app, which is also how store reviewers get in without an account).
- Then the server's web app in a WebView. Only that origin opens inside; other links go to the browser.
- Share a link or text to Read: the web app's `/share` sheet (follow the site, what do I know, search).
- The widget "Your five": today's five, how many are left, each row opens its article. About every hour it asks the server
  itself, with a key that opens only them (`WidgetServer.kt`).
- Back closes an open article, then leaves the app.
- Server down: a native page with "Try again" and "Change server" (also a launcher shortcut).
- A server that asks for a certificate (mutual TLS): Android's picker of the ones installed on the phone; the app
  keeps the name (`ClientCert.kt`).

Build: `make android` (JDK 21 and the Android SDK with `platforms;android-36` and `build-tools;36.0.0`): unit tests,
lint, the debug APK and the unsigned release APK and AAB. CI runs the same and keeps `app-debug.apk` as the
`opentodoread-android-debug` artifact. The version comes from `OTR_VERSION`.

## iOS (`mobile/ios`)

Swift and SwiftUI, Apple's frameworks only, iOS 17 or later. Bundle ids `app.open-todo.read` (app), `.widget`, `.share`,
sharing the App Group `group.app.open-todo.read`. The Xcode project is generated by XcodeGen from `project.yml` and not
committed: `brew install xcodegen`, then `make ios` (or `cd mobile/ios && xcodegen generate && open Read.xcodeproj`).

- The same first screen, demo, origin lock and "Change server" page as on Android.
- A server that asks for a certificate: the person's `.p12`, its key kept in the app's keychain (`ClientIdentity.swift`).
  The tests talk to a server on the simulator that wants one; the certificates in `ReadTests/Certificates` are theirs.
- The share extension leaves the shared page in the App Group and opens the app on `/share` (`opentodoread://share`).
- The widget "Your five" (small, medium, large) reads what the bridge left in the App Group and asks the
  server with a key that opens only the five, in the keychain the App Group shares (`WidgetServer.swift`); a row opens
  `opentodoread://item/ID`, which the app turns into `/?item=ID`.
- The swipe from the left edge goes back in the web history, which closes an article.
- No offline copy in the app: iOS gives a web view a service worker only for "app-bound domains", which would tie
  the build to one server. The web app's offline copy works in Safari.

`make ios`: unit tests on a simulator, an unsigned device build, and no third-party library in the binary. `make
ios-archive`: the TestFlight job's archive, signed ad hoc. CI runs both on macOS.

## Releasing the apps

Nothing reaches a store without the owner: CI only uploads to Google Play's internal testing track, and promoting a
build to production is a click in the Play Console.

**Android.** On a release tag, `release.yml` job `android` signs the APK and the AAB with the release key and the
release attaches both (`opentodo-read-android-X.Y.Z.apk`, `.aab`). The key lives in the `signing` environment, which
can wait for the owner's approval: `ANDROID_KEYSTORE_BASE64` (the keystore, PKCS12 or JKS, base64), `ANDROID_KEYSTORE_PASSWORD`,
`ANDROID_KEY_ALIAS`, `ANDROID_KEY_PASSWORD`. Then job `play` puts the AAB on the internal track with the changelog's
notes (`scripts/release/play-upload.mjs`), with `PLAY_SERVICE_ACCOUNT_JSON` in the `release` environment (a service
account with "Release apps to testing tracks" only). Without the secrets each job warns and the release goes on.
Google Play signs what it delivers with its own key (Play App Signing); the release key stays ours, for the APK.
The first upload of a new app is by hand in the Play Console (Play's API cannot create an app). The listing, data
safety and review answers are in `mobile/android/store/`.

**iOS.** After a release whose `mobile/ios` is not the one of the release before (`scripts/release/ios-changed.sh`; its
store texts do not count), `release.yml` calls `ios-testflight.yml` (ported from OpenTodo). A release that leaves the app
as it was sends nothing to Apple, nor does one named in `scripts/release/held-from-apple`, which leaves its place to a
version Apple is reviewing: the next release sends the app instead. If the last build never got there, run **Actions → iOS TestFlight** by hand. It archives the app,
makes this run's distribution certificate and profiles through the App Store Connect API (nothing stored: the key is
made on the runner and deleted), signs, uploads to TestFlight and waits until Apple has processed the build. A final tag then goes to App Store review
by itself (the maintainer's choice), with the tag's CHANGELOG section as What's New, and is released after approval; a
build Apple has not processed in time is submitted by running **Actions → iOS TestFlight** again with
`app_store: submit`. Secrets in the `release` environment: `APPLE_TEAM_ID`, `ASC_KEY_ID`, `ASC_ISSUER_ID`,
`ASC_KEY_P8` (an App Store Connect team key, role App Manager, or Admin when Apple asks for one to create a
certificate). **Actions → iOS register IDs** registers the three bundle ids with App Groups; the App Group itself and
the app record are made by hand once (the API cannot). Listing, privacy and review notes: `mobile/ios/store/`.

Never commit a keystore, `keystore.properties` or a service account (all ignored), and never paste one in a chat or an
issue.
