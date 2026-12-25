## Why

Some people let only their own devices reach a server at home: a proxy in front asks each for a certificate (mutual
TLS). A browser offers the one installed on the phone; Read's apps did not, so they could not connect, and said that
the server's certificate was not trusted, which is another problem. OpenTodo's Android app already does it.

## What Changes

- Both apps say when a server asks for a certificate, and offer **Choose certificate**, on the first screen and later.
- **Android** opens Android's picker of the certificates installed on the phone, as OpenTodo does. The app keeps the
  certificate's name; the key stays in Android's store.
- **iPhone** asks for the `.p12` file and its password: iOS gives apps no access to the certificates installed in
  Settings (Apple's QA1745). The key goes in the app's keychain, on that device only; the file and the password are not
  kept.
- The certificate is offered only to the server it was chosen for, for its pages, the check and the files saved from
  it. **Change server** forgets it.

Out of scope: certificates handed out by a company's device management, reading a certificate from a smart card, and
Read's own server asking for one (the proxy does). PLAN.md: the phone apps.

## Impact

- `mobile/ios/Read/ClientIdentity.swift` and `CertificatePicker.swift` (new), `StatusCheck.swift`, `SetupView.swift`,
  `ShellView.swift`, `Downloads.swift`, `ReadApp.swift`.
- `mobile/android/…/ClientCert.kt` (new), `StatusCheck.kt`, `SetupActivity.kt`, `MainActivity.kt`, `Saver.kt`,
  `Prefs.kt`.
- `docs/guide/phone.md`, `docs/install.md`, `docs/security/threat-model.md`. No dependency, no permission, no change to
  the server or the web app.
