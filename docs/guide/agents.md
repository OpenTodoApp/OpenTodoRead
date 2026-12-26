# Connected apps

An assistant such as Claude, another RSS app, the `otr` command or a script can use your Read. Each gets a key of its own, called a token, so you can remove one without touching the others.

## Connecting one

In **Settings › Connected apps** choose what to connect, give it a name and choose **Connect**. Read then shows the steps, and what to copy at each one. Copy the token at once: it is not shown again.

- **Claude**, on the web, computer and phone, and **Claude Code**: see below.
- **Another assistant**: the address and the token, for any that speaks MCP.
- **The command line**: `otr login`, with the address and the token.
- **A script**: the token, and a first request to try.

What is connected is at the top of the page, with when it was added and when it was last used. **Remove** stops it at once.

## Claude on the web, computer and phone

You add Read once, on the web or in the desktop app, and it is on your phone too.

1. In **Settings › Connected apps** choose **Claude** and **Connect**, and keep that page open.
2. Open [Claude’s connectors](https://claude.ai/customize/connectors), and choose **Add**, then **Add custom connector**.
3. Paste the address Read shows, which ends in `/mcp`, and continue.
4. To sign in, choose **API key**, paste the token and send it as **Authorization: Bearer**. If there is no **API key**, choose **No sign-in**, open **Request headers** (it may be in **Advanced**) and add `authorization` with the value Read shows under **There is no API key**, which starts with `Bearer`.
5. Choose **Add**.

In a chat, ask “What are my five of today in Read?”, or what you know about a subject. If Claude cannot see Read, turn it on under **+**.

Claude calls your Read from its own servers, so the address must open from the internet, over https. A Read you reach only at home works with Claude Code instead. Claude’s Free plan has room for one connector of this kind. On a Team or Enterprise plan the connector is for everyone in the organization, who would all read with your token: use Claude Code there.

## Claude Code

Choose **Claude Code** and **Connect**, then one of the two:

- **With a command**: run the one Read shows in a terminal. `/mcp` in Claude Code then shows `opentodoread` connected.
- **With the plugin**: write the two commands in Claude Code, and give it the address and the token when it asks. It also adds `/opentodo-read:today`, `/opentodo-read:know` and `/opentodo-read:sources`.

## What a token can do

Read, order, keep and search your articles, as you do in the app. It cannot change your account or password, the AI, or other tokens, and cannot connect your mailbox or your OpenTodo.

If a token is lost, remove it: it stops working at once.

To read in an RSS app you already have, make a password for it on the same page: see [Other RSS apps](apps.md).
