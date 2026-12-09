package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnifiedSkillNamespace(t *testing.T) {
	dir := t.TempDir()
	if err := invoke(t, dir, "init", "--adapters", "generic,codex,claude"); err != nil {
		t.Fatal(err)
	}
	for _, root := range []string{managed + "skills", ".agents/skills", ".claude/skills"} {
		entries, err := os.ReadDir(filepath.Join(dir, root))
		if err != nil || len(entries) != len(historicalSkills) {
			t.Fatalf("%s: %d entries: %v", root, len(entries), err)
		}
		for _, name := range historicalSkills {
			id := namespacePrefix + name
			p := filepath.Join(dir, root, id, "SKILL.md")
			b, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			if err := validateSkill("skills/"+id+"/SKILL.md", b); err != nil {
				t.Fatal(err)
			}
			canonical, err := os.ReadFile(filepath.Join(dir, managed, "skills", id, "SKILL.md"))
			if err != nil || !bytes.Equal(b, canonical) {
				t.Fatalf("adapter skill diverged: %s", p)
			}
		}
	}
}
func TestRejectInvalidSkillIdentity(t *testing.T) {
	for _, c := range []struct{ rel, body string }{
		{"skills/code-review/SKILL.md", "---\nname: code-review\n---\n"},
		{"skills/agentforge-code-review/SKILL.md", "---\nname: code-review\n---\n"},
		{"skills/agentforge-code-review/SKILL.md", "---\nname: agentforge-code-review\nname: agentforge-code-review\n---\n"},
		{"skills/agentforge-Code-review/SKILL.md", "---\nname: agentforge-Code-review\n---\n"},
		{"skills/agentforge-code-review/OTHER.md", "---\nname: agentforge-code-review\n---\n"},
	} {
		if err := validateSkill(c.rel, []byte(c.body)); err == nil {
			t.Fatalf("accepted invalid identity: %s", c.rel)
		}
	}
}
func TestFullHistoricalSkillMigration(t *testing.T) {
	for _, version := range []string{"0.1.0-dev.2", "0.1.0-dev.3", "0.1.0-dev.4"} {
		t.Run(version, func(t *testing.T) {
			dir := t.TempDir()
			if err := installLegacyFixture(dir, version); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(filepath.Join(dir, lockPath))
			if err != nil {
				t.Fatal(err)
			}
			var preview bytes.Buffer
			if err = run([]string{"update", "--root", dir, "--dry-run"}, &preview); err != nil {
				t.Fatal(err)
			}
			if strings.Count(preview.String(), "RETIRE ") != 30 {
				t.Fatalf("expected 30 planned retirements: %s", preview.String())
			}
			after, err := os.ReadFile(filepath.Join(dir, lockPath))
			if err != nil || !bytes.Equal(before, after) {
				t.Fatal("preview changed lock")
			}
			putExtra(t, dir, "PROJECT.md", "local")
			if err = invoke(t, dir, "update"); err != nil {
				t.Fatal(err)
			}
			if err = invoke(t, dir, "verify"); err != nil {
				t.Fatal(err)
			}
			for _, root := range []string{managed + "skills", ".agents/skills", ".claude/skills"} {
				for _, name := range historicalSkills {
					if _, err = os.Stat(filepath.Join(dir, root, name)); !os.IsNotExist(err) {
						t.Fatalf("old skill directory remains: %s/%s", root, name)
					}
					if _, err = os.Stat(filepath.Join(dir, root, namespacePrefix+name, "SKILL.md")); err != nil {
						t.Fatal(err)
					}
				}
			}
			b, err := os.ReadFile(filepath.Join(dir, "PROJECT.md"))
			if err != nil || string(b) != "local" {
				t.Fatal("project data changed")
			}
			if err = invoke(t, dir, "sync"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestNamespaceMultiPathInterruption(t *testing.T) {
	for _, cmd := range []string{"recover", "abort"} {
		t.Run(cmd, func(t *testing.T) {
			dir := t.TempDir()
			if err := installLegacyFixture(dir, "0.1.0-dev.4"); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(filepath.Join(dir, lockPath))
			if err != nil {
				t.Fatal(err)
			}
			root, desired, _ := pendingFixture(t, dir, before)
			prev, err := parseLock(before)
			if err != nil {
				t.Fatal(err)
			}
			old, err := canonical(prev)
			if err != nil {
				t.Fatal(err)
			}
			retired, err := retirements(prev, old, desired)
			if err != nil || len(retired) != 30 {
				t.Fatalf("unexpected retirement count: %d, %v", len(retired), err)
			}
			// Create all new skills and retire some old paths, leaving
			// a mixed intact state for the recovery/abort contract.
			for _, p := range sorted(retired) {
				successor, b, ok := historicalSkillRename(p, retired[p])
				if !ok {
					t.Fatal("missing historical mapping")
				}
				if err = write(root, successor, b, false); err != nil {
					t.Fatal(err)
				}
			}
			for _, p := range sorted(retired)[:15] {
				if err = root.Remove(p); err != nil {
					t.Fatal(err)
				}
			}
			if err = invoke(t, dir, cmd, "--dry-run"); err != nil {
				t.Fatal(err)
			}
			if err = invoke(t, dir, cmd); err != nil {
				t.Fatal(err)
			}
			if err = invoke(t, dir, "verify"); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(filepath.Join(dir, lockPath))
			if err != nil {
				t.Fatal(err)
			}
			if cmd == "abort" && !bytes.Equal(got, before) {
				t.Fatal("abort did not restore prior lock")
			}
			if cmd == "recover" && bytes.Equal(got, before) {
				t.Fatal("recovery did not commit target lock")
			}
		})
	}
}
