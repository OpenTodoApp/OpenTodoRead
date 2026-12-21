package skills

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const plugin = "../deploy/claude-plugin/opentodo-read"

// Each skill opens with frontmatter naming it and saying when to use it.
func checkFrontmatter(t *testing.T, name, body string) {
	t.Helper()
	if !strings.HasPrefix(body, "---\nname: "+name+"\ndescription: ") {
		t.Errorf("%s: frontmatter must start with its name and a description", name)
	}
	if !strings.Contains(body[4:], "\n---\n") {
		t.Errorf("%s: frontmatter is not closed", name)
	}
}

func TestFrontmatter(t *testing.T) {
	checkFrontmatter(t, CLIName, CLI)
	checkFrontmatter(t, MCPName, MCP)
	dirs, err := os.ReadDir(filepath.Join(plugin, "skills"))
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range dirs {
		raw, err := os.ReadFile(filepath.Join(plugin, "skills", d.Name(), "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		checkFrontmatter(t, d.Name(), string(raw))
	}
}

// The plugin carries the skills as they are here: edit them under skills/ and copy them over.
func TestPluginCopies(t *testing.T) {
	for name, body := range map[string]string{CLIName: CLI, MCPName: MCP} {
		raw, err := os.ReadFile(filepath.Join(plugin, "skills", name, "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		if string(raw) != body {
			t.Errorf("%s: the plugin's copy differs; cp skills/%[1]s/SKILL.md %s/skills/%[1]s/", name, plugin)
		}
	}
}

// The plugin's version is the latest release, the marketplace names it, and no file holds a token or an address.
func TestPluginManifests(t *testing.T) {
	var p struct {
		Name, Version string
		UserConfig    map[string]struct{ Sensitive bool }
	}
	read := func(path string, v any) {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		dec := json.NewDecoder(bytes.NewReader(raw))
		if err := dec.Decode(v); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
	read(filepath.Join(plugin, ".claude-plugin", "plugin.json"), &p)
	changelog, err := os.ReadFile("../CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	latest := regexp.MustCompile(`(?m)^## (\d+\.\d+\.\d+) `).FindSubmatch(changelog)
	if latest == nil || p.Version != string(latest[1]) {
		t.Errorf("plugin.json version %q, the latest release in CHANGELOG.md is %q", p.Version, latest)
	}
	if !p.UserConfig["token"].Sensitive {
		t.Error("the token must be sensitive, so Claude Code keeps it in the credential store")
	}
	var m struct {
		Plugins []struct{ Name, Source string }
	}
	read("../.claude-plugin/marketplace.json", &m)
	if len(m.Plugins) != 1 || m.Plugins[0].Name != p.Name || m.Plugins[0].Source != "./deploy/claude-plugin/opentodo-read" {
		t.Errorf("the marketplace must list the plugin %q from its folder: %+v", p.Name, m.Plugins)
	}
	secret := regexp.MustCompile(`otr_[A-Za-z0-9]{12,}|https?://[a-z0-9.-]+\.(?:com|net|org|dev|io)/mcp`)
	_ = filepath.WalkDir(plugin, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasSuffix(path, ".png") {
			return err
		}
		raw, _ := os.ReadFile(path)
		if loc := secret.Find(raw); loc != nil {
			t.Errorf("%s holds something shaped like a token or a server: %s", path, loc)
		}
		return nil
	})
}
