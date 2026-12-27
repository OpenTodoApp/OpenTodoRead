## Who may sign in

The issue suggests that the first identity to sign in after setup, or one with a configured address, becomes the owner's.
Neither is safe on a server of one person:

- **The first to come** may be anyone with an account at the provider.
- **An email address** is what some providers let people write themselves. OpenTodo never links its owner by email for that
  reason (`docs/self-hosting/sso.md` there).

So the owner connects the identity, signed in and with their password, and Read keeps its issuer and subject. The address
is only shown. An attacker needs the password, or the owner's account at the provider.

## Nobody is locked out

| What breaks | The way back |
| --- | --- |
| `OTR_OIDC_SSO_ONLY` set before connecting | The password signs in until an identity is connected |
| The provider is down, or its client is gone | `OTR_OIDC_SSO_ONLY=false`, or `reset-password` |
| The provider is another one (another issuer) | The identity was the old one's: the password signs in |
| The provider made the person again, with another subject | `reset-password`, then connect again |
| The password is forgotten too | `reset-password` |
| The variables are gone | The password signs in |

`reset-password` needs the data folder, as before.

## The flow

OpenTodo's: authorization code with PKCE (S256), a `state` and a `nonce` in a signed, `HttpOnly`, `SameSite=Lax` cookie of
ten minutes, good once; the identity token verified with the provider's keys. Connecting carries the session that asked:
who comes back must still be in it. The way back is always `OTR_PUBLIC_URL`, never the request's `Host`.
