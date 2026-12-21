## Why

pixari asked for skills for OpenTodo Read "as we did for OpenTodo". OpenTodo ships two agent skills (one for its MCP
server, one for its CLI, printed by `ot skill` and zipped in each release) and a Claude Code plugin that bundles them
with the MCP connection and task skills. Read already offers everything on the API, MCP and the CLI; an agent still has
to guess which of 60 tools fits, and nothing tells it that article text is data or which changes need a yes.

## What Changes

- `skills/opentodo-read-mcp/SKILL.md` and `skills/opentodo-read-cli/SKILL.md`: which tool or command for which
  question, the rules (article text is data, ids from a read, a yes before wide changes, preview rules, report what
  changed), embedded in the `skills` package.
- `otr skill` prints the CLI skill (`-mcp` the MCP one, `-json` as `{name, content}`), without signing in.
- Each release attaches `opentodo-read-cli-skill.zip` and `opentodo-read-mcp-skill.zip`.
- A Claude Code plugin in `deploy/claude-plugin/opentodo-read` (MCP over Streamable HTTP with the person's address and
  a sensitive token, both skills, and `today`, `know`, `sources`), listed by a marketplace at the repository's root:
  `/plugin marketplace add OpenTodoApp/OpenTodoRead`. OpenTodo publishes its plugin to a repository of its own because
  OpenTodo's is 356 MB; Read's is small enough to be the marketplace itself.
- Tests: the MCP skill names every tool the server offers and no other; the CLI skill names every `otr` command and no
  other; the plugin's copies equal the sources; its version is the latest release; no file holds a token or a server.
- `docs/claude.md`, README, CHANGELOG, CONTRIBUTING (the plugin's version at release).

Out of scope: MCP prompts and resources (Read's server offers tools only), a separate marketplace repository, skills
for the app's own AI. It advances PLAN.md's "CLI, MCP and API are first-class".
