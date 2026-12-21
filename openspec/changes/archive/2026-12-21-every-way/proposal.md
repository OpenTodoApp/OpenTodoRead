## Why

pixari's standing rule: everything on the API, MCP and the CLI ("Sempre tutto api, mcp, cli"). Writing the website's
API pages showed gaps: rules have no CLI command and only "add" in MCP, «Più tardi» has no CLI command, the question to
the articles and the summary are not MCP tools, labels and fetching now are not in the CLI.

## What Changes

- MCP: `list_rules`, `preview_rule`, `change_rule`, `remove_rule`, `rule_suggestions`, `dismiss_suggestion`,
  `ask_articles`, `summarize_article`.
- CLI: `otr rules` (list, add, `-preview`, `-change`, `-rm`, `-suggestions`, `-dismiss`), `otr later` (list, put off
  with `-until tonight|tomorrow|weekend|someday|TIME`, take back), `otr label`, `otr summary`, `otr fetch`.
- The question and the summary are shared by the API and MCP (no behaviour change for the API).

Out of scope: account, people and token routes (people only, in the app), on purpose.
