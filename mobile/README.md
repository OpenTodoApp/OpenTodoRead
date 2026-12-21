# Read on a phone

The web app is the engine. The phone apps are thin shells around the person's own Read server, as in OpenTodo
(`mobile/` there): they hold no reading logic, only what a browser tab can't do.

## Android (`mobile/android`)

Kotlin, platform APIs and AndroidX only (androidx.activity for Back), no third-party libraries. minSdk 26, targetSdk 36.

- First start: the address of the Read server, checked with `GET /api/v1/status`, saved on the device.
- Then the server's web app in a WebView. Only that origin opens inside; other links go to the browser.
- Share a link or text to Read: the web app's `/share` sheet (follow the site, what do I know, search).
- Back closes an open article, then leaves the app.
- Server down: a native page with "Try again" and "Change server" (also a launcher shortcut).

Build: `make android` (JDK 21 and the Android SDK with `platforms;android-36` and `build-tools;36.0.0`). CI runs the
same and keeps `app-debug.apk` as the `opentodoread-android-debug` artifact. The version comes from `OTR_VERSION`.

Not yet: signed releases, Google Play and F-Droid, iOS (needs an Apple team), widgets and notifications.
