// Package skills embeds the agent skills that ship with OpenTodo Read, as OpenTodo's do. opentodo-read-cli teaches an
// agent the `otr` command line (`otr skill` prints it); opentodo-read-mcp teaches it the MCP server. Both are attached
// to each release as zips and copied into the Claude Code plugin under deploy/claude-plugin/.
package skills

import _ "embed"

// CLIName is the CLI skill's name in its frontmatter.
const CLIName = "opentodo-read-cli"

// CLI is skills/opentodo-read-cli/SKILL.md.
//
//go:embed opentodo-read-cli/SKILL.md
var CLI string

// MCPName is the MCP skill's name in its frontmatter.
const MCPName = "opentodo-read-mcp"

// MCP is skills/opentodo-read-mcp/SKILL.md.
//
//go:embed opentodo-read-mcp/SKILL.md
var MCP string
