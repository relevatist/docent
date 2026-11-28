package assets

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/relevatist/docent/internal/tour"
)

func TestSkillFrontmatter(t *testing.T) {
	front, body, ok := strings.Cut(strings.TrimPrefix(Skill, "---\n"), "\n---\n")
	if !strings.HasPrefix(Skill, "---\n") || !ok {
		t.Fatal("SKILL.md has no frontmatter")
	}
	if !regexp.MustCompile(`(?m)^name: docent$`).MatchString(front) {
		t.Errorf("frontmatter has no `name: docent`:\n%s", front)
	}
	if !regexp.MustCompile(`(?m)^description: \S.*$`).MatchString(front) {
		t.Errorf("frontmatter has no description:\n%s", front)
	}
	for _, s := range []string{"$ZELLIJ", "docent open", "docent reload", "docent tour", "unsaved", "pseudocode", "call tree", "component tree", "file tree", "```diff", "```mermaid", "sequenceDiagram", "erDiagram"} {
		if !strings.Contains(body, s) {
			t.Errorf("SKILL.md body does not mention %q", s)
		}
	}
	for _, h := range []string{"agy", "antigravity", "claude", "codex", "omp", "oh-my-pi", "PostToolUse"} {
		if regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(h) + `\b`).MatchString(body) {
			t.Errorf("SKILL.md body mentions harness-specific %q", h)
		}
	}
	// The tour pane cannot show HTML, and docent diff is gone.
	for _, s := range []string{"html", "browser", "docent diff"} {
		if strings.Contains(strings.ToLower(body), s) {
			t.Errorf("SKILL.md body mentions %q", s)
		}
	}
}

func TestSkillTourExampleIsValidJSON(t *testing.T) {
	_, rest, ok := strings.Cut(Skill, "```json\n")
	if !ok {
		t.Fatal("SKILL.md has no json example")
	}
	example, _, _ := strings.Cut(rest, "\n```\n")
	if _, err := tour.Parse([]byte(example)); err != nil {
		t.Fatal(err)
	}
}

type hookGroup struct {
	Matcher string `json:"matcher"`
	Hooks   []struct {
		Type    string `json:"type"`
		Command string `json:"command"`
	} `json:"hooks"`
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatal(err)
	}
}

// checkReloadHook checks that groups run docent reload after each edit tool,
// and only after those.
func checkReloadHook(t *testing.T, groups []hookGroup, edit, other []string) {
	t.Helper()
	if len(groups) != 1 || len(groups[0].Hooks) != 1 {
		t.Fatalf("want one PostToolUse hook, got %+v", groups)
	}
	m := regexp.MustCompile("^(" + groups[0].Matcher + ")$")
	for _, tool := range edit {
		if !m.MatchString(tool) {
			t.Errorf("matcher %q misses %s", groups[0].Matcher, tool)
		}
	}
	for _, tool := range other {
		if m.MatchString(tool) {
			t.Errorf("matcher %q matches %s", groups[0].Matcher, tool)
		}
	}
	if h := groups[0].Hooks[0]; h.Type != "command" || h.Command != "docent reload --quiet" {
		t.Errorf("hook = %+v", h)
	}
}

func TestClaudeHooks(t *testing.T) {
	var cfg struct {
		Hooks map[string][]hookGroup `json:"hooks"`
	}
	readJSON(t, "claude-plugin/hooks/hooks.json", &cfg)
	checkReloadHook(t, cfg.Hooks["PostToolUse"], []string{"Edit", "Write", "MultiEdit", "NotebookEdit"}, []string{"Read", "Bash"})
}

func TestAntigravityHooks(t *testing.T) {
	var cfg map[string]map[string][]hookGroup
	readJSON(t, "antigravity-plugin/hooks.json", &cfg)
	if len(cfg) != 1 {
		t.Fatalf("want one named hook, got %+v", cfg)
	}
	checkReloadHook(t, cfg["docent-reload"]["PostToolUse"],
		[]string{"write_file", "edit_file"},
		[]string{"read_file", "run_command"})
}

func TestAntigravityPluginFiles(t *testing.T) {
	for _, name := range []string{"plugin.json", "hooks.json"} {
		if _, err := fs.Stat(AntigravityPlugin, name); err != nil {
			t.Error(err)
		}
	}
}

func TestClaudePluginFiles(t *testing.T) {
	for _, name := range []string{".claude-plugin/plugin.json", "hooks/hooks.json", "skills/docent/SKILL.md"} {
		if _, err := fs.Stat(ClaudePlugin, name); err != nil {
			t.Error(err)
		}
	}
}

func TestZellijPlugin(t *testing.T) {
	if !bytes.HasPrefix(ZellijPlugin, []byte("\x00asm")) {
		t.Errorf("ZellijPlugin does not start with the WASM magic bytes: % x", ZellijPlugin[:min(4, len(ZellijPlugin))])
	}
}

func TestZellijKeys(t *testing.T) {
	if _, err := exec.LookPath("zellij"); err != nil || testing.Short() {
		t.Skip("needs zellij")
	}
	dir := t.TempDir()
	data, err := os.ReadFile("zellij/keys.kdl")
	if err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(dir, "config.kdl")
	if err := os.WriteFile(cfg, data, 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("zellij", "--config", cfg, "--config-dir", dir, "setup", "--check").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "[CONFIG FILE]: Well defined.") {
		t.Errorf("zellij setup --check: %v\n%s", err, out)
	}
}
