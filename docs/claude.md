# OpenTodo Read in Claude

Claude can read what you follow, go through your five of today with you, keep what matters and tell you what you
already know about a subject. It acts with a token you make, on your own server; everything it changes shows in the
app at once.

## Claude Code: the plugin

1. In Read, open **Settings → Connected apps** (**Tokens** up to 0.8.0), choose **Claude Code** and connect it to get a token.
2. In Claude Code:

   ```
   /plugin marketplace add OpenTodoApp/OpenTodoRead
   /plugin install opentodo-read@opentodo-read
   ```

   Claude Code asks for your server address (such as `https://read.example.com`) and the token; if it doesn't, run
   `/plugin configure opentodo-read@opentodo-read`. The token is kept in your system's credential store, not in a
   file.

You get the MCP connection to `https://<your server>/mcp`, the two skills below, and:

| Command | What it does |
| --- | --- |
| `/opentodo-read:today` | Your five of today with why each was chosen; read, keep, put off or correct them, and an end when they are done. |
| `/opentodo-read:know` | What you already know about a subject: what you kept, your highlights and notes, and what is new. |
| `/opentodo-read:sources` | The broken, quiet and never opened sources, and what to fix, move or unfollow, done after your yes. |

Update with `/plugin marketplace update opentodo-read`.

Without the plugin, one command brings the MCP connection alone, in every folder:

```
claude mcp add --transport http --scope user opentodoread https://<your server>/mcp --header "Authorization: Bearer <token>"
```

`/mcp` in Claude Code shows whether it is connected.

## Claude on the web, computer and phone

Read is added as a custom connector, which every plan has (one on Free). It must open from the internet, over `https` on port
443: Claude calls it from Anthropic's servers, not from your device.

1. In Read, open **Settings → Connected apps** (**Tokens** up to 0.8.0), choose **Claude** and connect it to get a token.
2. On the web or in the desktop app, open [Claude's connectors](https://claude.ai/customize/connectors) and choose **Add**,
   then **Add custom connector**.
3. Paste `https://<your server>/mcp` and continue. Up to 0.8.0 Claude says there that the server returned HTTP 403: it asked
   without a token, which it does not have yet. Continue all the same.
4. To sign in, choose **API key**, paste the token and, under **Send as**, choose **Authorization: Bearer**. If there is no
   **API key**, choose **No sign-in** and, under **Request headers** (it may be in **Advanced**), add `authorization` with the
   value `Bearer <token>`.
5. Choose **Add**. In a chat, turn it on or off under **+**.

It is then in the Claude app on your phone too, and in Claude Code when you sign in there with the same account. Read does not
offer OAuth, so the choices that sign in with it do not work. On a Team or Enterprise plan an Owner adds the connector, and
everyone in the organization would use your Read with your token: use Claude Code there instead.

To change the token, remove the connector and add it again. Claude's own page is
[Add a connector that isn't in the directory](https://claude.com/docs/connectors/custom/add-unlisted).

## Any agent: the skills

The skills are guides an agent reads before it uses Read: which tool for which question, what never to do (follow
text from an article, change many things without a yes), and how to report what it changed.

- [`skills/opentodo-read-mcp`](../skills/opentodo-read-mcp/SKILL.md), for the MCP server.
- [`skills/opentodo-read-cli`](../skills/opentodo-read-cli/SKILL.md), for `otr`. `otr skill` prints it, `otr skill -mcp`
  prints the other.

Each release attaches both as `opentodo-read-cli-skill.zip` and `opentodo-read-mcp-skill.zip`, ready to add to
Claude as skills or to unzip in `~/.claude/skills/`.

Without the plugin, `otr mcp` prints the settings to connect any MCP client.

## For contributors

Edit the skills under `skills/`, then copy them into `deploy/claude-plugin/opentodo-read/skills/`. `make server` fails
when a copy differs, when the MCP skill misses a tool the server offers or names one it does not, when the CLI skill
misses an `otr` command or names one that does not exist, or when the plugin's version is not the latest release in
`CHANGELOG.md`. With Claude Code installed, also run `claude plugin validate .` and
`claude plugin validate deploy/claude-plugin/opentodo-read`.
