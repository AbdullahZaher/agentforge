package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
)

// The selected adapter discovery roots and the canonical managed tree are
// exclusive namespaces. Extra files can shadow canonical role/skill names,
// so the lock's expected entries alone are not a sufficient integrity check.
// We reject rather than remove or adopt any unexpected entry.
func verifyInventory(r *os.Root, expected map[string][]byte) error {
	if err := verifyDiscovery(r, expected); err != nil {
		return err
	}
	roots := []string{".agentforge/managed", ".codex/agents", ".agents/skills", ".claude/agents", ".claude/skills"}
	for _, root := range roots {
		allowedDirs := map[string]bool{}
		for p := range expected {
			if !strings.HasPrefix(p, root+"/") {
				continue
			}
			for d := path.Dir(p); d != "."; d = path.Dir(d) {
				allowedDirs[d] = true
				if d == root {
					break
				}
			}
		}
		if !allowedDirs[root] {
			continue
		}
		// Check each ancestor explicitly; ReadDir must not follow an
		// unchecked symlink even when the expected files are missing.
		parts := strings.Split(root, "/")
		missing := false
		for i := range parts {
			p := strings.Join(parts[:i+1], "/")
			info, err := r.Lstat(p)
			if errors.Is(err, fs.ErrNotExist) {
				missing = true
				break
			}
			if err != nil {
				return err
			}
			if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("invalid managed discovery directory: %s", p)
			}
		}
		if missing {
			continue
		}
		var scan func(string) error
		scan = func(dir string) error {
			entries, err := fs.ReadDir(r.FS(), dir)
			if err != nil {
				return err
			}
			for _, entry := range entries {
				p := path.Join(dir, entry.Name())
				info, err := r.Lstat(p)
				if err != nil {
					return err
				}
				if info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
					if !allowedDirs[p] {
						return fmt.Errorf("unexpected managed directory: %s; inspect manually", p)
					}
					if err := scan(p); err != nil {
						return err
					}
					continue
				}
				if info.Mode().IsRegular() && (entry.Name() == ".DS_Store" || entry.Name() == "Thumbs.db") {
					continue
				}
				if _, ok := expected[p]; !ok || !info.Mode().IsRegular() {
					return fmt.Errorf("unexpected managed entry: %s; inspect manually", p)
				}
			}
			return nil
		}
		if err := scan(root); err != nil {
			return err
		}
	}
	return nil
}
