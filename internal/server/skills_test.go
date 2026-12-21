package server

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/OpenTodoApp/OpenTodoRead/skills"
)

// The MCP skill names every tool the server offers, and the skills name no tool it does not (a name with an
// underscore in backticks is taken for a tool).
func TestSkillsNameTheTools(t *testing.T) {
	offered := map[string]bool{}
	for _, tool := range mcpTools {
		offered[tool["name"].(string)] = true
	}
	named := regexp.MustCompile("`([a-z]+(?:_[a-z]+)+)`")
	bodies := map[string]string{skills.MCPName: skills.MCP}
	tasks, _ := filepath.Glob("../../deploy/claude-plugin/opentodo-read/skills/*/SKILL.md")
	for _, path := range tasks {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		bodies[path] = string(raw)
	}
	if len(tasks) == 0 {
		t.Fatal("no plugin skills found")
	}
	for name, body := range bodies {
		for _, m := range named.FindAllStringSubmatch(body, -1) {
			if !offered[m[1]] {
				t.Errorf("%s names %s, which the MCP server does not offer", name, m[1])
			}
		}
	}
	inMCP := map[string]bool{}
	for _, m := range regexp.MustCompile("`([a-z_]+)`").FindAllStringSubmatch(skills.MCP, -1) {
		inMCP[m[1]] = true
	}
	for tool := range offered {
		if !inMCP[tool] {
			t.Errorf("skills/%s/SKILL.md does not say when to use %s", skills.MCPName, tool)
		}
	}
}
