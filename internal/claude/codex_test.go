package claude

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDiscoverCodex(t *testing.T) {
	home := t.TempDir()
	proj := t.TempDir()
	skill := func(name string) string {
		return "---\nname: " + name + "\ndescription: does " + name + "\n---\nbody\n"
	}
	write(t, filepath.Join(home, ".codex", "skills", "mine", "SKILL.md"), skill("mine"))
	write(t, filepath.Join(home, ".codex", "skills", ".system", "imagegen", "SKILL.md"), skill("imagegen"))
	write(t, filepath.Join(home, ".codex", "plugins", "cache", "m", "pdf", "1.0", "skills", "pdf", "SKILL.md"), skill("pdf"))
	write(t, filepath.Join(home, ".agents", "skills", "shared", "SKILL.md"), skill("shared"))
	write(t, filepath.Join(home, ".codex", "AGENTS.md"), "Always write tests.\n")
	write(t, filepath.Join(proj, "AGENTS.md"), "Never use tabs.\n")
	write(t, filepath.Join(proj, ".agents", "skills", "repo", "SKILL.md"), skill("repo"))

	in, err := DiscoverCodex(Options{Home: home, Project: proj})
	if err != nil {
		t.Fatal(err)
	}
	if in.Agent != "Codex CLI" {
		t.Fatalf("agent = %q", in.Agent)
	}
	got := map[string]bool{}
	for _, s := range in.Skills {
		got[s.Name] = true
	}
	for _, want := range []string{"mine", "imagegen", "pdf", "shared", "repo"} {
		if !got[want] {
			t.Errorf("missing skill %q; got %v", want, got)
		}
	}
	if len(in.ClaudeMD) != 2 {
		t.Errorf("AGENTS.md files = %d, want 2", len(in.ClaudeMD))
	}
}

func TestDiscoverCodexOnlyEnabledPlugins(t *testing.T) {
	home := t.TempDir()
	proj := t.TempDir()
	skill := func(name string) string {
		return "---\nname: " + name + "\ndescription: does " + name + "\n---\nbody\n"
	}
	cache := filepath.Join(home, ".codex", "plugins", "cache")
	// Same plugin cached from two marketplaces; only one is enabled.
	write(t, filepath.Join(cache, "openai-bundled", "visualize", "1.0.132", "skills", "visualize", "SKILL.md"), skill("visualize"))
	write(t, filepath.Join(cache, "openai-curated-remote", "visualize", "1.0.131", "skills", "visualize", "SKILL.md"), skill("visualize"))
	write(t, filepath.Join(cache, "openai-curated-remote", "templates", "0.1.1", "skills", "dark", "SKILL.md"), skill("dark"))
	write(t, filepath.Join(cache, "openai-bundled", "browser", "1.0", "skills", "browser", "SKILL.md"), skill("browser"))
	write(t, filepath.Join(home, ".codex", "config.toml"), `model = "gpt-6.3-astra"

[plugins."visualize@openai-bundled"]
enabled = true

[plugins."browser@openai-bundled"]
enabled = false  # turned off

[mcp_servers.x]
command = "x"
`)
	in, err := DiscoverCodex(Options{Home: home, Project: proj})
	if err != nil {
		t.Fatal(err)
	}
	count := map[string]int{}
	for _, s := range in.Skills {
		count[s.Name]++
	}
	if count["visualize"] != 1 {
		t.Errorf("visualize loaded %d times, want 1 (only the enabled marketplace)", count["visualize"])
	}
	if count["dark"] != 0 || count["browser"] != 0 {
		t.Errorf("disabled / not-enabled plugins were read: %v", count)
	}

	// No plugin tables in config.toml: every cached plugin is considered.
	write(t, filepath.Join(home, ".codex", "config.toml"), "model = \"gpt-6.3-astra\"\n")
	in, _ = DiscoverCodex(Options{Home: home, Project: proj})
	count = map[string]int{}
	for _, s := range in.Skills {
		count[s.Name]++
	}
	if count["visualize"] != 2 || count["dark"] != 1 || count["browser"] != 1 {
		t.Errorf("without plugin tables every cached plugin should be read: %v", count)
	}
}
