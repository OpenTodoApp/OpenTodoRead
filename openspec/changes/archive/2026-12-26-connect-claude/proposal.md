# Connecting Claude

## Why

Settings › Tokens was named after the key, not after what people come to do, and did not say how to add Read to Claude: a command for Claude Code appeared only once a token was made, and
nothing covered Claude on the web, computer and phone.

## What Changes

- The page is **Connected apps**: what is connected comes first, then what else can be. The word token stays where the key is
  shown, and the address of the page does not change.
- Claude and Claude Code are choices of their own, beside another assistant.
- Once the token is made, the page shows numbered steps, with what to copy at each one. For Claude: a custom connector with the
  token as its API key, or as a request header where the dialog has no API key. For Claude Code: the command, or the plugin.
- The command adds Read for the person (`--scope user`), not only for the folder it is run in. `otr mcp` prints the same.
- `/mcp` answers 401, not 403, to a request without a token from anywhere: Claude tries the address before it has one, and
  showed an error. The cookie still never signs in there.
- The guide and `docs/claude.md` say the same.

## Out of scope

Signing in to `/mcp` with OAuth. No new route, token or dependency.
