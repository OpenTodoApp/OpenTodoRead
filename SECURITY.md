# Security

Found a problem? Please report it privately through
[GitHub's form](https://github.com/OpenTodoApp/OpenTodoRead/security/advisories/new), not in a public issue.

## Now (stage 0)

The server holds no accounts and no data of anyone yet. It already has the defaults the rest is built on:

- Every route needs a sign-in, except those marked public in the code with a reason; a test checks them all.
- Changes are accepted only from the app's own address (`OTR_PUBLIC_URL`).
- A strict content security policy, nothing loaded from elsewhere, no framing, no referrer, HSTS over https.
- The image runs as a non-root user, read-only, without capabilities, and writes only to `/data`.
- No telemetry. The server contacts no address.

## What comes, and how it will be protected

- **Fetching any address a person gives** is the largest risk of a reader. Every outbound request will go through one
  package that refuses private and local addresses, limits size and time, and follows redirects only to addresses it
  would accept.
- **Fetched text is untrusted.** It is shown sanitised, and given to an AI only as data, never as instructions. What an
  AI may change is limited, recorded and undoable.
- **Keys for AI providers** will be stored encrypted, with the key in a separate file, as in OpenTodoFamily.
