# Tokens and agents

A token is a key you give to a program so that it can use your Read: the `otr` command, a script, or an assistant such as Claude. Each has its own, so you can remove one without touching the others.

## Making one

In **Settings › Tokens** choose what to connect, give it a name and choose **Make a token**. Read then shows what to copy, each with its button. Copy it at once: it is not shown again.

- **Claude**, on the web, computer and phone, and **Claude Code**: see below.
- **Another assistant**: the address and the token, for any that speaks MCP.
- **The command line**: `otr login`, with the address and the token.
- **A script**: the token, and a first request to try.

Under **Connected** is what uses your Read, when it was added and when it was last used.

## Claude on the web, computer and phone

You add Read once, on the web or in the desktop app, and it is on your phone too.

1. Make a token for **Claude** in **Settings › Tokens**, and keep that page open.
2. Open [Claude’s connectors](https://claude.ai/customize/connectors), and choose **Add**, then **Add custom connector**.
3. Paste the address Read shows, which ends in `/mcp`, and continue.
4. To sign in, choose **API key**, paste the token and send it as **Authorization: Bearer**. If there is no **API key**, choose **No sign-in**, open **Request headers** (it may be in **Advanced**) and add `authorization` with the value Read shows under **There is no API key**, which starts with `Bearer`.
5. Choose **Add**.

In a chat, ask “What are my five of today in Read?”, or what you know about a subject. If Claude cannot see Read, turn it on under **+**.

Claude calls your Read from its own servers, so the address must open from the internet, over https. A Read you reach only at home works with Claude Code instead. Claude’s Free plan has room for one connector of this kind. On a Team or Enterprise plan the connector is for everyone in the organization, who would all read with your token: use Claude Code there.

## Claude Code

Make a token for **Claude Code**, then choose one of the two:

- **With a command**: run the one Read shows in a terminal. `/mcp` in Claude Code then shows `opentodoread` connected.
- **With the plugin**: write the two commands in Claude Code, and give it the address and the token when it asks. It also adds `/opentodo-read:today`, `/opentodo-read:know` and `/opentodo-read:sources`.

## What a token can do

Read, order, keep and search your articles, as you do in the app. It cannot change your account or password, the AI, or other tokens, and cannot connect your mailbox or your OpenTodo.

If a token is lost, remove it: it stops working at once.

To read in an RSS app you already have, make a password for it on the same page: see [Other RSS apps](apps.md).
