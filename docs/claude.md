# OpenTodo Read in Claude

Claude can read what you follow, go through your five of today with you, keep what matters and tell you what you
already know about a subject. It acts with a token you make, on your own server; everything it changes shows in the
app at once.

## Claude Code: the plugin

1. In Read, make a token in **Settings → Tokens**.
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
