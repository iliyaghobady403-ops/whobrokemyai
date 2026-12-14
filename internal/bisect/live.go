package bisect

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// LocalScriptChecker runs a user-supplied script with the currently-enabled
// skill names in the environment. Exit 0 = good (pass), non-zero = still bad.
// This is the opt-in live path: the script may call Claude Code and cost tokens.
type LocalScriptChecker struct {
	Script string
	Env    []string
	Dir    string
}

// Check implements Checker.
func (c *LocalScriptChecker) Check(enabled []Suspect) (CheckResult, error) {
	if c.Script == "" {
		return CheckResult{}, fmt.Errorf("live check requires --check <script>")
	}
	names := make([]string, len(enabled))
	for i, s := range enabled {
		names[i] = s.Name
	}
	cmd := exec.Command(c.Script)
	cmd.Dir = c.Dir
	cmd.Env = append(append([]string{}, os.Environ()...), c.Env...)
	cmd.Env = append(cmd.Env, "WHOBROKEMYAI_ENABLED="+strings.Join(names, ","))
	cmd.Env = append(cmd.Env, "WHOBROKEMYAI_ENABLED_COUNT="+fmt.Sprintf("%d", len(names)))
	out, err := cmd.CombinedOutput()
	detail := strings.TrimSpace(string(out))
	if err == nil {
		return CheckResult{OK: true, Detail: detail}, nil
	}
	if _, ok := err.(*exec.ExitError); ok {
		return CheckResult{OK: false, Detail: detail}, nil
	}
	return CheckResult{}, fmt.Errorf("check script: %w\n%s", err, detail)
}

// RenameDisabler temporarily renames SKILL.md files that should be disabled so
// Claude Code cannot discover them, then restores them. Used by the live path
// when the user wants automatic toggling.
type RenameDisabler struct {
	Root string // unused; each Suspect carries its Path
}

// Apply disables every skill whose name is NOT in enabled, by renaming
// SKILL.md → SKILL.md.whobrokemyai.bak. Returns a restore function.
func (d *RenameDisabler) Apply(all, enabled []Suspect) (restore func() error, err error) {
	keep := map[string]bool{}
	for _, s := range enabled {
		keep[s.Name] = true
	}
	var moved []string
	restore = func() error {
		var first error
		for i := len(moved) - 1; i >= 0; i-- {
			bak := moved[i]
			orig := strings.TrimSuffix(bak, ".whobrokemyai.bak")
			if e := os.Rename(bak, orig); e != nil && first == nil {
				first = e
			}
		}
		return first
	}
	for _, s := range all {
		if keep[s.Name] {
			continue
		}
		if s.Path == "" {
			continue
		}
		bak := s.Path + ".whobrokemyai.bak"
		if err := os.Rename(s.Path, bak); err != nil {
			_ = restore()
			return nil, fmt.Errorf("disable %s: %w", s.Name, err)
		}
		moved = append(moved, bak)
	}
	return restore, nil
}

// WrapWithDisabler returns a Checker that disables non-enabled skills, runs
// inner, then restores. Safe to use with defer-style restore on error too.
func WrapWithDisabler(all []Suspect, inner Checker) Checker {
	return CheckerFunc(func(enabled []Suspect) (CheckResult, error) {
		d := &RenameDisabler{}
		restore, err := d.Apply(all, enabled)
		if err != nil {
			return CheckResult{}, err
		}
		defer func() { _ = restore() }()
		return inner.Check(enabled)
	})
}

// CheckerFunc adapts a function to Checker.
type CheckerFunc func([]Suspect) (CheckResult, error)

// Check implements Checker.
func (f CheckerFunc) Check(enabled []Suspect) (CheckResult, error) { return f(enabled) }

// EnsureScript checks that a path looks executable / present.
func EnsureScript(path string) error {
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	if st.IsDir() {
		return fmt.Errorf("%s is a directory", path)
	}
	if filepath.Ext(path) == "" && st.Mode()&0o111 == 0 {
		return fmt.Errorf("%s is not executable", path)
	}
	return nil
}
