// Package claude locates and reads a Claude Code installation's configuration:
// its skills, plugins, settings files and CLAUDE.md memory files. Everything is
// read-only. The same layout is documented at
// https://code.claude.com/docs/en/settings and /docs/en/skills.
package claude

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/iliyaghobady403-ops/whobrokemyai/internal/diag"
)

// Install is a discovered Claude Code configuration.
type Install struct {
	Agent      string   // "Claude Code" (default) or "Codex CLI"
	UserDir    string   // e.g. ~/.claude
	ProjectDir string   // e.g. <repo>/.claude
	Dirs       []string // every config dir actually found
	Skills     []diag.Skill
	ClaudeMD   []MemoryFile
	Settings   []SettingsFile
}

// MemoryFile is a CLAUDE.md (always-loaded instructions).
type MemoryFile struct {
	Path    string
	Scope   diag.Scope
	Content string
	ModTime time.Time
}

// SettingsFile is a parsed settings.json.
type SettingsFile struct {
	Path    string
	Scope   diag.Scope
	Content string
	ModTime time.Time
}

// Options tunes discovery, mostly so tests can point at a fixture tree.
type Options struct {
	// Home overrides the user home (where ~/.claude lives). Empty uses os.UserHomeDir.
	Home string
	// Project overrides the working directory to search upward for .claude.
	Project string
}

// Discover walks the standard locations and returns what it finds. Missing
// directories are not errors; a clean machine simply yields empty slices.
func Discover(opt Options) (*Install, error) {
	home := opt.Home
	if home == "" {
		if env := os.Getenv("CLAUDE_CONFIG_DIR"); env != "" {
			home = filepath.Dir(env)
		}
	}
	if home == "" {
		h, err := os.UserHomeDir()
		if err == nil {
			home = h
		}
	}
	proj := opt.Project
	if proj == "" {
		proj, _ = os.Getwd()
	}

	in := &Install{}
	if home != "" {
		in.UserDir = filepath.Join(home, ".claude")
		if env := os.Getenv("CLAUDE_CONFIG_DIR"); env != "" && opt.Home == "" {
			in.UserDir = env
		}
	}
	in.ProjectDir = findProjectDir(proj)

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

	// Skills from every config dir: <dir>/skills/*/SKILL.md and plugin skills.
	for _, d := range in.Dirs {
		scope := diag.ScopeUser
		if d == in.ProjectDir {
			scope = diag.ScopeProject
		}
		in.Skills = append(in.Skills, readSkillsDir(filepath.Join(d, "skills"), scope, "")...)
		in.Skills = append(in.Skills, readPluginSkills(filepath.Join(d, "plugins"))...)
	}

	// Settings files, in precedence order (low to high).
	for _, d := range in.Dirs {
		scope := diag.ScopeUser
		if d == in.ProjectDir {
			scope = diag.ScopeProject
		}
		addSettings(&in.Settings, filepath.Join(d, "settings.json"), scope)
		if d == in.ProjectDir {
			addSettings(&in.Settings, filepath.Join(d, "settings.local.json"), diag.ScopeLocal)
		}
	}

	// CLAUDE.md memory files.
	if in.UserDir != "" {
		addMemory(&in.ClaudeMD, filepath.Join(in.UserDir, "CLAUDE.md"), diag.ScopeUser)
	}
	if in.ProjectDir != "" {
		root := filepath.Dir(in.ProjectDir)
		addMemory(&in.ClaudeMD, filepath.Join(root, "CLAUDE.md"), diag.ScopeProject)
		addMemory(&in.ClaudeMD, filepath.Join(root, "CLAUDE.local.md"), diag.ScopeLocal)
	}

	sort.SliceStable(in.Skills, func(i, j int) bool {
		if in.Skills[i].Name == in.Skills[j].Name {
			return in.Skills[i].Scope < in.Skills[j].Scope
		}
		return in.Skills[i].Name < in.Skills[j].Name
	})
	return in, nil
}

func findProjectDir(start string) string {
	dir := start
	for i := 0; i < 40 && dir != "" ; i++ {
		cand := filepath.Join(dir, ".claude")
		if st, err := os.Stat(cand); err == nil && st.IsDir() {
			return cand
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}

func addSettings(dst *[]SettingsFile, path string, scope diag.Scope) {
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	st, _ := os.Stat(path)
	mt := time.Time{}
	if st != nil {
		mt = st.ModTime()
	}
	*dst = append(*dst, SettingsFile{Path: path, Scope: scope, Content: string(b), ModTime: mt})
}

func addMemory(dst *[]MemoryFile, path string, scope diag.Scope) {
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	st, _ := os.Stat(path)
	mt := time.Time{}
	if st != nil {
		mt = st.ModTime()
	}
	*dst = append(*dst, MemoryFile{Path: path, Scope: scope, Content: string(b), ModTime: mt})
}

func readPluginSkills(pluginsDir string) []diag.Skill {
	var out []diag.Skill
	entries, err := os.ReadDir(pluginsDir)
	if err != nil {
		return out
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		plugin := e.Name()
		skillsDir := filepath.Join(pluginsDir, plugin, "skills")
		out = append(out, readSkillsDir(skillsDir, diag.ScopePlugin, plugin)...)
	}
	return out
}

func readSkillsDir(dir string, scope diag.Scope, plugin string) []diag.Skill {
	var out []diag.Skill
	entries, err := os.ReadDir(dir)
	if err != nil {
		return out
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		path := filepath.Join(dir, e.Name(), "SKILL.md")
		b, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		st, _ := os.Stat(path)
		name, desc, body := parseSkill(string(b), e.Name())
		sk := diag.Skill{
			Name:        name,
			Description: desc,
			Scope:       scope,
			Plugin:      plugin,
			Path:        path,
			DescChars:   len(desc),
			BodyChars:   len(body),
			Triggers:    Tokenize(name + " " + desc),
		}
		if st != nil {
			sk.ModTime = st.ModTime()
		}
		out = append(out, sk)
	}
	return out
}

// parseSkill pulls name and description from YAML frontmatter and returns the
// remaining body. It is deliberately forgiving: it only needs two keys.
func parseSkill(content, fallbackName string) (name, desc, body string) {
	name = fallbackName
	s := strings.ReplaceAll(content, "\r\n", "\n")
	if strings.HasPrefix(s, "---\n") {
		if end := strings.Index(s[4:], "\n---"); end >= 0 {
			fm := s[4 : 4+end]
			body = strings.TrimPrefix(s[4+end+4:], "\n")
			for _, ln := range strings.Split(fm, "\n") {
				k, v, ok := splitKey(ln)
				if !ok {
					continue
				}
				switch strings.ToLower(k) {
				case "name":
					if v != "" {
						name = v
					}
				case "description":
					desc = v
				}
			}
			return name, desc, body
		}
	}
	return name, desc, content
}

func splitKey(line string) (key, val string, ok bool) {
	i := strings.Index(line, ":")
	if i <= 0 {
		return "", "", false
	}
	key = strings.TrimSpace(line[:i])
	val = strings.TrimSpace(line[i+1:])
	val = strings.Trim(val, "\"'")
	if strings.ContainsAny(key, " \t") {
		return "", "", false
	}
	return key, val, true
}

var stop = map[string]bool{
	"the": true, "a": true, "an": true, "and": true, "or": true, "to": true,
	"of": true, "for": true, "in": true, "on": true, "with": true, "when": true,
	"use": true, "this": true, "that": true, "is": true, "are": true, "be": true,
	"your": true, "you": true, "it": true, "as": true, "by": true, "from": true,
	"skill": true, "should": true, "used": true, "using": true, "any": true,
}

// Tokenize lowercases, splits on non-letters, and drops short stop words.
// It is the shared basis for overlap scoring.
func Tokenize(s string) []string {
	var out []string
	seen := map[string]bool{}
	cur := strings.Builder{}
	flush := func() {
		if cur.Len() == 0 {
			return
		}
		w := cur.String()
		cur.Reset()
		if len(w) < 3 || stop[w] {
			return
		}
		if !seen[w] {
			seen[w] = true
			out = append(out, w)
		}
	}
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			cur.WriteRune(r)
		} else {
			flush()
		}
	}
	flush()
	return out
}
