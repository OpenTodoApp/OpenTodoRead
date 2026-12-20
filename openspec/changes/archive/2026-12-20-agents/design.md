# Design

## Tokens

Like sessions: a random secret with the prefix `otr_`, stored as its SHA-256, the last use written at most once an
hour. A request with a bearer token ignores the cookie, so a page can never mix the two, and skips the Origin check,
since CSRF needs a credential the browser sends by itself. Routes that change who can do what (`humansOnly`) refuse
tokens: an agent that leaks a token cannot make another or lock the person out.

## MCP

The Streamable HTTP transport allows a server to answer each POST with one JSON object and no session. That is all
this needs: tools that read and change the person's reading. No hand-rolled streams, no SDK dependency. Arguments are
checked against the schema strictly (unknown fields are refused). Tool results say that article text is data; the
server's instructions say the same. The app's cookie does not open MCP.

## CLI

`otr` uses only the REST API and the standard library, keeps the address and token in the user's config directory
(mode 0600), and accepts `OTR_URL` and `OTR_TOKEN`. Every command has `-json`. `otr mcp` prints the settings for an MCP
client.
