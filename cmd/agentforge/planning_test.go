package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func taskExample(id, role, status string, write, depends []string) task {
	return task{ID: id, Role: role, Status: status, Risk: "high", Write: write, DependsOn: depends, Acceptance: []string{"verified acceptance"}}
}
func TestPlanDependenciesAndOverlap(t *testing.T) {
	r := registry{Schema: 1, MaxParallel: 4, Tasks: []task{
		taskExample("T1", "A04", "READY", []string{"src/api"}, nil),
		taskExample("T2", "A04", "READY", []string{"SRC/API/handler.go"}, nil),
		taskExample("T3", "A06", "READY", []string{"tests"}, nil),
		taskExample("T4", "A11", "READY", nil, []string{"T1"}),
	}}
	p, err := planRegistry(r)
	if err != nil || !slices.Equal(p.Batch, []string{"T1", "T3"}) || !slices.Equal(p.Waiting, []string{"T4"}) || !slices.Equal(p.Conflicts, []string{"T2"}) {
		t.Fatalf("%+v %v", p, err)
	}
}
func TestPlanRejectsUnsafe(t *testing.T) {
	cases := [][]task{
		{taskExample("T1", "A04", "READY", nil, []string{"T2"}), taskExample("T2", "A06", "READY", nil, []string{"T1"})},
		{taskExample("T1", "A11", "READY", []string{"src"}, nil)},
		{taskExample("T1", "A04", "READY", []string{"../outside"}, nil)},
		{taskExample("T1", "A04", "READY", []string{".git/config"}, nil)},
		{taskExample("T1", "A04", "READY", []string{".agentforge-pending.json"}, nil)},
		{taskExample("T1", "A04", "READY", []string{".github/workflows/ci.yml"}, nil)},
		{taskExample("T1", "A04", "READY", []string{"SECURITY.md"}, nil)},
		{taskExample("T1", "A04", "IN_PROGRESS", []string{"src"}, nil), taskExample("T2", "A06", "IN_PROGRESS", []string{"src/test"}, nil)},
		{taskExample("T1", "A04", "DONE", nil, []string{"MISSING"})},
	}
	for i, c := range cases {
		if _, err := planRegistry(registry{Schema: 1, MaxParallel: 4, Tasks: c}); err == nil {
			t.Fatalf("accepted case %d", i)
		}
	}
}
func TestStrictJSON(t *testing.T) {
	for _, b := range []string{`{"schema":1,"Schema":2}`, `{"schema":1,"ſchema":2}`, `{"schema":1,"schema":2}`, `{"schema":1}{}`, `{"unknown":1}`, `{"Schema":1}`, `{"tasks":[{"ID":"T"}]}`, `{"tasks":[{"id":"T","ID":"U"}]}`} {
		var r registry
		if err := decodeStrict([]byte(b), &r); err == nil {
			t.Fatalf("accepted %s", b)
		}
	}
}
func TestCompatibleUpgrade(t *testing.T) {
	for _, version := range []string{"0.1.0-dev.2", "0.1.0-dev.3", "0.1.0-dev.4"} {
		t.Run(version, func(t *testing.T) {
			dir := t.TempDir()
			if err := installLegacyFixture(dir, version); err != nil {
				t.Fatal(err)
			}
			p := filepath.Join(dir, lockPath)
			b, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			if err = invoke(t, dir, "verify"); err != nil {
				t.Fatal(err)
			}
			if err = invoke(t, dir, "update", "--dry-run"); err != nil {
				t.Fatal(err)
			}
			after, err := os.ReadFile(p)
			if err != nil || string(after) != string(b) {
				t.Fatal("preview changed lock", err)
			}
			if err = invoke(t, dir, "update"); err != nil {
				t.Fatal(err)
			}
			after, err = os.ReadFile(p)
			if err != nil || !strings.Contains(string(after), "1.0.0") {
				t.Fatal("version not upgraded", err)
			}
			if err = invoke(t, dir, "verify"); err != nil {
				t.Fatal(err)
			}
			if _, err = os.Stat(filepath.Join(dir, oldReviewSkill)); !os.IsNotExist(err) {
				t.Fatal("legacy skill remains", err)
			}
			if _, err = os.Stat(filepath.Join(dir, newReviewSkill)); err != nil {
				t.Fatal("namespaced skill missing", err)
			}
			if _, err = os.Stat(filepath.Join(dir, ".agentforge/managed/templates/TASKS.json")); err != nil {
				t.Fatal("missing new template", err)
			}
		})
	}
}

func TestContextAndPlanCommands(t *testing.T) {
	dir := t.TempDir()
	if err := invoke(t, dir, "init"); err != nil {
		t.Fatal(err)
	}
	if err := invoke(t, dir, "context", "--role", "A03"); err != nil {
		t.Fatal(err)
	}
	if err := invoke(t, dir, "context", "--role", "UNKNOWN"); err == nil {
		t.Fatal("accepted unknown role")
	}
	b, err := json.Marshal(registry{Schema: 1, MaxParallel: 2, Tasks: []task{taskExample("T1", "A04", "READY", []string{"src"}, nil)}})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "tasks.json"), b, 0600); err != nil {
		t.Fatal(err)
	}
	if err = invoke(t, dir, "plan", "--tasks", "tasks.json"); err != nil {
		t.Fatal(err)
	}
}

func installLegacyFixture(dir, version string) error {
	r, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer r.Close()
	ps, as := []string{"go", "high"}, []string{"claude", "codex"}
	files, err := renderVersion(version, ps, as)
	if err != nil {
		return err
	}
	l := lock{Schema: 1, Version: version, Profiles: ps, Adapters: as, Files: map[string]string{}}
	for p, b := range files {
		l.Files[p] = digest(b)
		if err = write(r, p, b, false); err != nil {
			return err
		}
	}
	lb, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	return write(r, lockPath, append(lb, '\n'), false)
}
func TestHistoricalBundleMatchesUnchangedContent(t *testing.T) {
	for _, version := range []string{"0.1.0-dev.2", "0.1.0-dev.3", "0.1.0-dev.4"} {
		ps, err := profiles()
		if err != nil {
			t.Fatal(err)
		}
		// Choose all technology profiles but a single assurance tier.
		ps = slices.DeleteFunc(ps, func(p string) bool { return p == "standard" || p == "critical" })
		as := []string{"claude", "codex", "generic"}
		old, err := renderVersion(version, ps, as)
		if err != nil {
			t.Fatal(err)
		}
		current, err := render(ps, as)
		if err != nil {
			t.Fatal(err)
		}
		for p, b := range old {
			if successor, content, ok := historicalSkillRename(p, b); ok {
				if string(content) != string(current[successor]) {
					t.Fatal("unexpected skill rename")
				}
				continue
			}
			if string(b) != string(current[p]) {
				t.Fatalf("unexpected historical drift: %s", p)
			}
		}
		delta := 1
		if version == "0.1.0-dev.4" {
			delta = 0
		}
		if len(current) != len(old)+delta {
			t.Fatal("unexpected historical inventory difference")
		}
	}
}
func TestHistoricalUpgradeConflict(t *testing.T) {
	dir := t.TempDir()
	if err := installLegacyFixture(dir, "0.1.0-dev.3"); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, ".agentforge/managed/templates/TASKS.json")
	if err := os.WriteFile(p, []byte("local content"), 0600); err != nil {
		t.Fatal(err)
	}
	lockBefore, err := os.ReadFile(filepath.Join(dir, lockPath))
	if err != nil {
		t.Fatal(err)
	}
	if err := invoke(t, dir, "update"); err == nil {
		t.Fatal("upgrade overwrote unmanaged file")
	}
	b, err := os.ReadFile(p)
	if err != nil || string(b) != "local content" {
		t.Fatal("local content lost", err)
	}
	b, err = os.ReadFile(filepath.Join(dir, lockPath))
	if err != nil || string(b) != string(lockBefore) {
		t.Fatal("old lock changed", err)
	}
}

func TestProtectedScopePolicy(t *testing.T) {
	for _, p := range []string{"AGENTS.override.md", "nested/AGENTS.override.md", ".mcp.json", ".cursor/rules/x", ".cursorrules", ".windsurfrules", ".gitmodules", ".gitattributes", ".gitlab-ci.yml", ".husky/pre-commit", "docs/security.md", "SECURITY.md", "CONTRIBUTING.md", "docs/contributing.md"} {
		if scopeValid(p) {
			t.Fatalf("accepted protected path %s", p)
		}
	}
	for _, p := range []string{"src/content/security.md", "site/pages/contributing.md", "docs/architecture.md", "src/api"} {
		if !scopeValid(p) {
			t.Fatalf("rejected ordinary scope %s", p)
		}
	}
}
