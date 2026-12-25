## Decisions

**D1. One certificate, for one server.** The apps know one server, so they keep one certificate, tied to its host and
port. A challenge from anywhere else is answered without it.

**D2. iPhone: an identity in the keychain, not the file.** Keeping the `.p12` and its password would be simpler, but it
would keep a password the person did not mean to give away, and WebKit hands an identity to its network process as a
reference to a keychain item. The app has nothing else in the keychain, so forgetting empties its identities, keys and
certificates. The items are `AfterFirstUnlockThisDeviceOnly`: sound goes on with the screen locked, and no backup or other
device gets them. The keychain outlives an app that is deleted, the settings do not: a certificate with no server in
the settings is removed at the next start.

**D3. Naming the refusal.** A proxy refuses in several ways: it ends the handshake, drops the connection just after it
(TLS 1.3), or answers with a page (nginx's 400). What they have in common is that it asked first. So the check records
that it was asked, and a failure or a 400, 401 or 403 after that is about the certificate. A server that can do without
one answers as usual and nothing is asked of the person. A server certificate that is not trusted stays its own reason.

**D4. Android: the app asks the server itself.** The web view tells the app once that a server asks. The web app may
then open from its offline copy, and the refusal would never be seen; so the app repeats its status check, with the same
certificate, and shows the page only when that is refused.

**D5. The person starts it.** The picker opens from **Choose certificate**, never by itself.

## Risks

- `SecPKCS12Import` tells a wrong password and a file it cannot decrypt apart badly, so the message names both.
- Android's picker and store need a phone: the unit tests cover the connection, not the picker.

## Screens

The first screen gains one button, under the reason, only when a server asks. The page shown when Read does not answer
has the same button first. One column at 390 px and on a tablet, as they are now.
