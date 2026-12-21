## Why

A home server is opened at `http://192.168.1.5:8080`, at `http://umbrel.local` and perhaps at a domain, and app stores
(Umbrel, CasaOS, Unraid, TrueNAS, Runtipi) install with nothing to set. Without `OTR_PUBLIC_URL` Read assumed
`http://localhost:8080`, so on any other address even making the account was refused with `wrong_address`. OpenTodo works
at whatever address it is opened at.

## What Changes

- Without `OTR_PUBLIC_URL`, a change is accepted when it comes from the page at the very address the request was sent to
  (its `Origin` is its `Host`). With it, nothing changes: only that address is accepted.
- Without it, the sign-in cookie is `Secure` when a proxy on a private network says the visitor uses https
  (`X-Forwarded-Proto`), and links from OpenTodo point to the address the owner last signed in at.
- `compose.yaml` no longer sets an address by itself.

## Impact

- `internal/server`, `cmd/opentodoread`, `compose.yaml`, README, SECURITY.md, the threat model. No migration, no new
  variable. Servers that set `OTR_PUBLIC_URL`, the Coolify ones included, behave as before.
