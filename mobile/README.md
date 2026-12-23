# Read on a phone

The web app is the engine. The phone apps are thin shells around the person's own Read server, as in OpenTodo
(`mobile/` there): they hold no reading logic, only what a browser tab can't do.

## The bridge, version 1

The page tells the app what only an app can show (`web/src/appShell.ts`), as JSON `{v: 1, kind, …}`:

| kind | data | the app |
| --- | --- | --- |
| `today` | `picks: [{id, title, source, minutes?, read}]` | keeps them for the home-screen widget "Your five" |
| `signed-out` | | empties the widget |

Android listens as `window.ReadApp` (a web message listener for the saved origin, main frame only); iOS as the
`readApp` script message handler (same rule). A widget row opens `/?item=ID` in the app.

## Android (`mobile/android`)

Kotlin, platform APIs and AndroidX only (androidx.activity for Back, androidx.webkit for the bridge), no third-party
libraries. minSdk 26, targetSdk 36. Application id `app.opentodo.read` (debug builds `app.opentodo.read.debug`).

- First start: the address of the Read server, checked with `GET /api/v1/status`, saved on the device; or "Try the
  demo" (demo-read.open-todo.app, which is also how store reviewers get in without an account).
- Then the server's web app in a WebView. Only that origin opens inside; other links go to the browser.
- Share a link or text to Read: the web app's `/share` sheet (follow the site, what do I know, search).
- The widget "Your five": today's five as the page last told them, how many are left, each row opens its article.
- Back closes an open article, then leaves the app.
- Server down: a native page with "Try again" and "Change server" (also a launcher shortcut).

Build: `make android` (JDK 21 and the Android SDK with `platforms;android-36` and `build-tools;36.0.0`): unit tests,
lint, the debug APK and the unsigned release APK and AAB. CI runs the same and keeps `app-debug.apk` as the
`opentodoread-android-debug` artifact. The version comes from `OTR_VERSION`.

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

Never commit a keystore, `keystore.properties` or a service account (all ignored), and never paste one in a chat or an
issue.
