package main

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
)

// Only the selected project-local adapter layout is supported. Fail closed
// on alternate discovery inputs rather than interpreting vendor config.
func verifyDiscovery(r *os.Root, expected map[string][]byte) error {
	_, generic := expected["AGENTS.md"]
	_, claude := expected["CLAUDE.md"]
	codex := false
	for p := range expected {
		if strings.HasPrefix(p, ".codex/agents/") {
			codex = true
			break
		}
	}
	if !generic && !claude {
		return nil
	}
	count := 0
	return fs.WalkDir(r.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == "." {
			return nil
		}
		count++
		if count > 250000 || strings.Count(p, "/") > 128 {
			return fmt.Errorf("discovery scan limit exceeded; use manual adapter on a reviewed isolated checkout")
		}
		name := strings.ToLower(d.Name())
		parent := path.Dir(p)
		if name == ".git" && d.IsDir() {
			return fs.SkipDir
		}
		block := func() error {
			return fmt.Errorf("unsupported alternate project discovery entry: %s; inspect manually or use manual adapter", p)
		}
		if generic && name == "agents.override.md" {
			return block()
		}
		// No project-local Codex config or alternate skills root is
		// interpreted by this offline installer, even if benign.
		lower := strings.ToLower(p)
		if codex && (lower == ".codex/config.toml" || lower == ".codex/skills") {
			return block()
		}
		if codex && (name == ".codex" || name == ".agents") {
			if parent != "." || d.Name() != name || !d.IsDir() {
				return block()
			}
		}
		if claude && name == ".claude" {
			if parent != "." || d.Name() != name || !d.IsDir() {
				return block()
			}
		}
		// Symlinked ordinary directories are not traversed by WalkDir.
		// The supported runtime starts at the actual repository root,
		// never inside a symlinked subtree or a nested project.
		return nil
	})
}
