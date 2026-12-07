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
