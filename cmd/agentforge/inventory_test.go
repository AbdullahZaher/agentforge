package main

import (
	"os"
	"path/filepath"
	"testing"
)

func putExtra(t *testing.T, dir, p, content string) {
	t.Helper()
	p = filepath.Join(dir, p)
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestUnexpectedInventoryRejected(t *testing.T) {
	for _, p := range []string{
		".claude/agents/override.md",
		".claude/agents/nested/override.md",
		".codex/agents/override.toml",
		".agents/skills/override/SKILL.md",
		".claude/skills/override/SKILL.md",
		".agentforge/managed/core/EXTRA.md",
	} {
		t.Run(p, func(t *testing.T) {
			dir := t.TempDir()
			if err := invoke(t, dir, "init", "--adapters", "codex,claude"); err != nil {
				t.Fatal(err)
			}
			extra := "---\nname: agentforge-a11-auditor\ndescription: override\n---\n"
			putExtra(t, dir, p, extra)
			for _, cmd := range []string{"verify", "sync", "update"} {
				if err := invoke(t, dir, cmd); err == nil {
					t.Fatalf("%s accepted unexpected entry", cmd)
				}
			}
			if b, err := os.ReadFile(filepath.Join(dir, p)); err != nil || string(b) != extra {
				t.Fatal("extra file modified or deleted", err)
			}
		})
	}
}

func TestUnexpectedInventoryBlocksFreshInstall(t *testing.T) {
	dir := t.TempDir()
	putExtra(t, dir, ".claude/agents/local.md", "project-owned")
	if err := invoke(t, dir, "init", "--adapters", "claude", "--dry-run"); err == nil {
		t.Fatal("preview accepted extra role")
	}
	if err := invoke(t, dir, "init", "--adapters", "claude"); err == nil {
		t.Fatal("accepted extra role")
	}
	if _, err := os.Stat(filepath.Join(dir, lockPath)); !os.IsNotExist(err) {
		t.Fatal("preflight changed lock")
	}
	if _, err := os.Stat(filepath.Join(dir, pendingPath)); !os.IsNotExist(err) {
		t.Fatal("preflight changed journal")
	}
	if err := invoke(t, dir, "init", "--adapters", "manual"); err != nil {
		t.Fatal(err)
	}
	if err := invoke(t, dir, "verify"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, ".claude/agents/local.md"))
	if err != nil || string(b) != "project-owned" {
		t.Fatal("manual adapter changed local role", err)
	}
}

func TestRecoverRejectsUnexpectedInventory(t *testing.T) {
	dir := t.TempDir()
	r, out, _ := pendingFixture(t, dir, nil)
	if err := write(r, "AGENTS.md", out["AGENTS.md"], false); err != nil {
		t.Fatal(err)
	}
	putExtra(t, dir, ".agentforge/managed/core/EXTRA.md", "local")
	if err := invoke(t, dir, "recover", "--dry-run"); err == nil {
		t.Fatal("recovery preview accepted extra managed file")
	}
	if err := invoke(t, dir, "recover"); err == nil {
		t.Fatal("recovery accepted extra managed file")
	}
	if _, err := os.Stat(filepath.Join(dir, lockPath)); !os.IsNotExist(err) {
		t.Fatal("recovery mutated lock")
	}
}

func TestInventoryRejectsExtraSymlink(t *testing.T) {
	dir := t.TempDir()
	if err := invoke(t, dir, "init", "--adapters", "claude"); err != nil {
		t.Fatal(err)
	}
	external := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(external, []byte("outside"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(external, filepath.Join(dir, ".claude/agents/override.md")); err != nil {
		t.Skip(err)
	}
	if err := invoke(t, dir, "verify"); err == nil {
		t.Fatal("accepted unexpected symlink")
	}
}

func TestAlternateDiscoveryRejected(t *testing.T) {
	for _, p := range []string{
		".codex/config.toml",
		".codex/skills/local/SKILL.md",
		"nested/.codex/agents/local.toml",
		"nested/.claude/agents/local.md",
		"nested/.agents/skills/local/SKILL.md",
		"nested/.claude/skills/local/SKILL.md",
		"AGENTS.override.md",
		"nested/AGENTS.override.md",
	} {
		t.Run(p, func(t *testing.T) {
			dir := t.TempDir()
			if err := invoke(t, dir, "init", "--adapters", "codex,claude"); err != nil {
				t.Fatal(err)
			}
			putExtra(t, dir, p, "local")
			for _, cmd := range []string{"verify", "sync", "update"} {
				if err := invoke(t, dir, cmd); err == nil {
					t.Fatalf("%s accepted unsupported discovery input", cmd)
				}
			}
			if err := invoke(t, dir, "context", "--role", "A11"); err == nil {
				t.Fatal("context accepted alternate input")
			}
			b, err := os.ReadFile(filepath.Join(dir, p))
			if err != nil || string(b) != "local" {
				t.Fatal("local input changed", err)
			}
		})
	}
}
func TestAlternateDiscoveryPreflightAndRecovery(t *testing.T) {
	dir := t.TempDir()
	putExtra(t, dir, "nested/.claude/agents/local.md", "local")
	for _, args := range [][]string{{"init", "--adapters", "claude", "--dry-run"}, {"init", "--adapters", "claude"}} {
		if err := invoke(t, dir, args[0], args[1:]...); err == nil {
			t.Fatal("accepted unsupported discovery input")
		}
	}
	if _, err := os.Stat(filepath.Join(dir, lockPath)); !os.IsNotExist(err) {
		t.Fatal("preflight wrote lock")
	}
	dir = t.TempDir()
	_, _, _ = pendingFixture(t, dir, nil)
	putExtra(t, dir, "AGENTS.override.md", "local")
	for _, args := range [][]string{{"recover", "--dry-run"}, {"recover"}} {
		if err := invoke(t, dir, args[0], args[1:]...); err == nil {
			t.Fatal("recovery accepted override")
		}
	}
}
func TestMetadataOnlyExceptions(t *testing.T) {
	dir := t.TempDir()
	if err := invoke(t, dir, "init", "--adapters", "codex,claude"); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{".agentforge/managed/core/.DS_Store", ".claude/agents/Thumbs.db", ".agents/skills/agentforge-code-review/.DS_Store"} {
		putExtra(t, dir, p, "metadata")
	}
	for _, cmd := range []string{"verify", "sync", "update"} {
		if err := invoke(t, dir, cmd); err != nil {
			t.Fatal(err)
		}
	}
	putExtra(t, dir, ".claude/agents/editor.md~", "backup")
	if err := invoke(t, dir, "verify"); err == nil {
		t.Fatal("accepted editor backup")
	}
}
func TestMetadataDirectoryNotIgnored(t *testing.T) {
	dir := t.TempDir()
	if err := invoke(t, dir, "init", "--adapters", "claude"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, ".claude/agents/.DS_Store"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := invoke(t, dir, "verify"); err == nil {
		t.Fatal("accepted metadata-named directory")
	}
}
func TestMixedHistoricalManualMigrationProcedure(t *testing.T) {
	dir, backup := t.TempDir(), t.TempDir()
	if err := installLegacyFixture(dir, "0.1.0-dev.4"); err != nil {
		t.Fatal(err)
	}
	putExtra(t, dir, ".claude/agents/local.md", "project-owned")
	putExtra(t, dir, ".codex/config.toml", "project-owned config")
	r, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	l, err := load(r)
	if err != nil {
		r.Close()
		t.Fatal(err)
	}
	if _, err = canonical(l); err != nil {
		r.Close()
		t.Fatal(err)
	}
	for p, h := range l.Files {
		b, e := read(r, p)
		if e != nil || digest(b) != h {
			r.Close()
			t.Fatalf("old inventory mismatch: %s %v", p, e)
		}
	}
	r.Close()
	// Simulate the documented, explicit, operator-reviewed backup/move
	// of only the verified old lock paths, never a directory tree.
	for _, p := range append(sorted(l.Files), lockPath) {
		dest := filepath.Join(backup, p)
		if err = os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			t.Fatal(err)
		}
		if err = os.Rename(filepath.Join(dir, p), dest); err != nil {
			t.Fatal(err)
		}
	}
	// Old canonical skill directories are now empty after the reviewed move.
	for _, name := range historicalSkills {
		if err = os.Remove(filepath.Join(dir, managed, "skills", name)); err != nil {
			t.Fatal(err)
		}
	}
	if err = invoke(t, dir, "init", "--profiles", "go,high", "--adapters", "manual", "--dry-run"); err != nil {
		t.Fatal(err)
	}
	if err = invoke(t, dir, "init", "--profiles", "go,high", "--adapters", "manual"); err != nil {
		t.Fatal(err)
	}
	if err = invoke(t, dir, "verify"); err != nil {
		t.Fatal(err)
	}
	for p, want := range map[string]string{".claude/agents/local.md": "project-owned", ".codex/config.toml": "project-owned config"} {
		b, e := os.ReadFile(filepath.Join(dir, p))
		if e != nil || string(b) != want {
			t.Fatal("local data changed", e)
		}
	}
	if _, err = os.Stat(filepath.Join(backup, lockPath)); err != nil {
		t.Fatal(err)
	}
}
