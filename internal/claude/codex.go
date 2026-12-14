// Codex CLI discovery: user skills, bundled system skills, plugin-cache skills,
// the cross-agent ~/.agents/skills directory, and AGENTS.md instruction files.
// Read-only, like the Claude Code discovery.
package claude

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/iliyaghobady403-ops/whobrokemyai/internal/diag"
)

// DiscoverCodex walks the standard Codex CLI locations under Home and Project.
func DiscoverCodex(opt Options) (*Install, error) {
	home := opt.Home
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	proj := opt.Project
	if proj == "" {
		proj, _ = os.Getwd()
	}

	in := &Install{Agent: "Codex CLI"}
	if home != "" {
		in.UserDir = filepath.Join(home, ".codex")
	}
	in.ProjectDir = findUp(proj, ".codex")

	seen := map[string]bool{}
	addDir := func(d string) {
		if d == "" || seen[d] {
			return
		}
		if st, err := os.Stat(d); err == nil && st.IsDir() {
			seen[d] = true
			in.Dirs = append(in.Dirs, d)
		}
	}
	addDir(in.UserDir)
	addDir(in.ProjectDir)

	if in.UserDir != "" {
		skills := filepath.Join(in.UserDir, "skills")
		in.Skills = append(in.Skills, readSkillsDir(skills, diag.ScopeUser, "")...)
		// Bundled system skills ship with Codex under skills/.system.
		for _, s := range readSkillsDir(filepath.Join(skills, ".system"), diag.ScopePlugin, "codex-system") {
			in.Skills = append(in.Skills, s)
		}
		enabled := codexEnabledPlugins(filepath.Join(in.UserDir, "config.toml"))
		in.Skills = append(in.Skills, readCodexPluginSkills(filepath.Join(in.UserDir, "plugins", "cache"), enabled)...)
	}
	if home != "" {
		agents := filepath.Join(home, ".agents", "skills")
		if got := readSkillsDir(agents, diag.ScopeUser, ""); len(got) > 0 {
			addDir(filepath.Join(home, ".agents"))
			in.Skills = append(in.Skills, got...)
		}
	}

	root := proj
	if in.ProjectDir != "" {
		root = filepath.Dir(in.ProjectDir)
		in.Skills = append(in.Skills, readSkillsDir(filepath.Join(in.ProjectDir, "skills"), diag.ScopeProject, "")...)
	} else if r := findUpFile(proj, "AGENTS.md"); r != "" {
		root = r
	}
	if projAgents := findUpFile(proj, ".agents"); projAgents != "" {
		in.Skills = append(in.Skills, readSkillsDir(filepath.Join(projAgents, ".agents", "skills"), diag.ScopeProject, "")...)
	}

	// AGENTS.md plays the role CLAUDE.md plays for Claude Code.
	if in.UserDir != "" {
		addMemory(&in.ClaudeMD, filepath.Join(in.UserDir, "AGENTS.md"), diag.ScopeUser)
		addSettings(&in.Settings, filepath.Join(in.UserDir, "config.toml"), diag.ScopeUser)
	}
	addMemory(&in.ClaudeMD, filepath.Join(root, "AGENTS.md"), diag.ScopeProject)
	addMemory(&in.ClaudeMD, filepath.Join(root, "AGENTS.override.md"), diag.ScopeLocal)

	sort.SliceStable(in.Skills, func(i, j int) bool {
		if in.Skills[i].Name == in.Skills[j].Name {
			return in.Skills[i].Scope < in.Skills[j].Scope
		}
		return in.Skills[i].Name < in.Skills[j].Name
	})
	return in, nil
}

var codexPluginHeader = regexp.MustCompile(`^\[plugins\."([^"]+)"\]\s*(#.*)?$`)
var codexEnabledLine = regexp.MustCompile(`^enabled\s*=\s*(true|false)\s*(#.*)?$`)

// codexEnabledPlugins reads the [plugins."<plugin>@<marketplace>"] tables in
// config.toml and returns plugin id -> enabled. A nil map means the config has
// no plugin tables at all, in which case every cached plugin is considered.
// Codex only loads plugins enabled there, so cached copies from other
// marketplaces must not be reported as duplicates or overlaps.
func codexEnabledPlugins(configPath string) map[string]bool {
	f, err := os.Open(configPath)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out map[string]bool
	current := ""
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") {
			current = ""
			if m := codexPluginHeader.FindStringSubmatch(line); m != nil {
				current = m[1]
				if out == nil {
					out = map[string]bool{}
				}
				if _, ok := out[current]; !ok {
					out[current] = false
				}
			}
			continue
		}
		if current != "" {
			if m := codexEnabledLine.FindStringSubmatch(line); m != nil {
				out[current] = m[1] == "true"
			}
		}
	}
	return out
}

// readCodexPluginSkills reads plugins/cache/<marketplace>/<plugin>/<version>/skills/*/SKILL.md.
// When a plugin has several cached versions, only the newest (by mtime) is read.
// When enabled is non-nil, only plugins enabled in config.toml are read.
func readCodexPluginSkills(cache string, enabled map[string]bool) []diag.Skill {
	var out []diag.Skill
	markets, err := os.ReadDir(cache)
	if err != nil {
		return out
	}
	for _, m := range markets {
		if !m.IsDir() {
			continue
		}
		plugins, err := os.ReadDir(filepath.Join(cache, m.Name()))
		if err != nil {
			continue
		}
		for _, p := range plugins {
			if !p.IsDir() {
				continue
			}
			if enabled != nil && !enabled[p.Name()+"@"+m.Name()] {
				continue
			}
			pdir := filepath.Join(cache, m.Name(), p.Name())
			versions, err := os.ReadDir(pdir)
			if err != nil {
				continue
			}
			newest, newestT := "", int64(-1)
			for _, v := range versions {
				if !v.IsDir() {
					continue
				}
				if info, err := v.Info(); err == nil && info.ModTime().UnixNano() > newestT {
					newest, newestT = v.Name(), info.ModTime().UnixNano()
				}
			}
			if newest == "" {
				continue
			}
			out = append(out, readSkillsDir(filepath.Join(pdir, newest, "skills"), diag.ScopePlugin, p.Name())...)
		}
	}
	return out
}

// findUp walks upward from start looking for a directory named name and
// returns its path, or "".
func findUp(start, name string) string {
	if d := findUpFile(start, name); d != "" {
		p := filepath.Join(d, name)
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
	}
	return ""
}

// findUpFile walks upward from start and returns the directory containing name.
func findUpFile(start, name string) string {
	dir := start
	for i := 0; i < 40 && dir != ""; i++ {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}
