## 1. Skills

- [x] 1.1 `skills/opentodo-read-mcp` and `skills/opentodo-read-cli`, embedded (`go test ./skills`)
- [x] 1.2 `otr skill [-mcp] [-json]` without signing in (`go test ./cmd/otr -run TestSkill`)
- [x] 1.3 The MCP skill names every tool and no other (`go test ./internal/server -run TestSkillsNameTheTools`); the CLI skill every command and no other (`TestSkill`)
- [x] 1.4 Release attaches both zips (`release.yml`, Checksums)

## 2. Claude Code plugin

- [x] 2.1 Marketplace at the root, plugin in `deploy/claude-plugin/opentodo-read` with `.mcp.json`, a sensitive token and `today`, `know`, `sources` (`claude plugin validate`)
- [x] 2.2 Copies, version and no secrets checked (`go test ./skills`)
- [x] 2.3 `docs/claude.md`, README, CHANGELOG, CONTRIBUTING
