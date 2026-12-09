package main

import (
	"bytes"
	"encoding/json"
	forge "github.com/AbdullahZaher/agentforge"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func pendingFixture(t *testing.T, dir string, prior []byte) (*os.Root, map[string][]byte, []byte) {
	t.Helper()
	r, e := os.OpenRoot(dir)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { r.Close() })
	ps, as := []string{"go", "high"}, []string{"generic"}
	if len(prior) > 0 {
		l, e := parseLock(prior)
		if e != nil {
			t.Fatal(e)
		}
		ps, as = l.Profiles, l.Adapters
	}
	out, e := render(ps, as)
	if e != nil {
		t.Fatal(e)
	}
	l := lock{Schema: 1, Version: forge.Version, Profiles: ps, Adapters: as, Files: map[string]string{}}
	for p, b := range out {
		l.Files[p] = digest(b)
	}
	after, e := json.MarshalIndent(l, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	after = append(after, '\n')
	if e = beginPending(r, prior, after); e != nil {
		t.Fatal(e)
	}
	return r, out, after
}
func TestRecoverPartialInitialInstall(t *testing.T) {
	dir := t.TempDir()
	r, out, _ := pendingFixture(t, dir, nil)
	if e := write(r, "AGENTS.md", out["AGENTS.md"], false); e != nil {
		t.Fatal(e)
	}
	if e := invoke(t, dir, "verify"); e == nil {
		t.Fatal("pending install passed verify")
	}
	if e := invoke(t, dir, "init"); e == nil {
		t.Fatal("pending install allowed new install")
	}
	if e := invoke(t, dir, "recover", "--dry-run"); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(filepath.Join(dir, lockPath)); !os.IsNotExist(e) {
		t.Fatal("preview wrote lock")
	}
	if e := invoke(t, dir, "recover"); e != nil {
		t.Fatal(e)
	}
	if e := invoke(t, dir, "verify"); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(filepath.Join(dir, pendingPath)); !os.IsNotExist(e) {
		t.Fatal("pending not cleared")
	}
}
func TestRecoverPreservesUnexpectedLocalBytes(t *testing.T) {
	dir := t.TempDir()
	r, _, _ := pendingFixture(t, dir, nil)
	if e := write(r, "AGENTS.md", []byte("local content"), false); e != nil {
		t.Fatal(e)
	}
	if e := invoke(t, dir, "recover"); e == nil {
		t.Fatal("overwrote local content")
	}
	b, e := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if e != nil || string(b) != "local content" {
		t.Fatal("lost local file", e)
	}
	if _, e = os.Stat(filepath.Join(dir, lockPath)); !os.IsNotExist(e) {
		t.Fatal("preflight mutated lock")
	}
}
func TestRecoverHistoricalUpgrade(t *testing.T) {
	dir := t.TempDir()
	if e := installLegacyFixture(dir, "0.1.0-dev.3"); e != nil {
		t.Fatal(e)
	}
	before, e := os.ReadFile(filepath.Join(dir, lockPath))
	if e != nil {
		t.Fatal(e)
	}
	r, out, after := pendingFixture(t, dir, before)
	p := ".agentforge/managed/templates/TASKS.json"
	if e = write(r, p, out[p], false); e != nil {
		t.Fatal(e)
	}
	if e = invoke(t, dir, "recover"); e != nil {
		t.Fatal(e)
	}
	got, e := os.ReadFile(filepath.Join(dir, lockPath))
	if e != nil || !bytes.Equal(got, after) {
		t.Fatal("lock not recovered", e)
	}
	if e = invoke(t, dir, "verify"); e != nil {
		t.Fatal(e)
	}
}
func TestRecoverAfterLockWrite(t *testing.T) {
	dir := t.TempDir()
	r, out, after := pendingFixture(t, dir, nil)
	for p, b := range out {
		if e := write(r, p, b, false); e != nil {
			t.Fatal(e)
		}
	}
	if e := write(r, lockPath, after, false); e != nil {
		t.Fatal(e)
	}
	if e := invoke(t, dir, "recover"); e != nil {
		t.Fatal(e)
	}
	if e := invoke(t, dir, "verify"); e != nil {
		t.Fatal(e)
	}
}
func TestRecoverRejectsCorruptJournal(t *testing.T) {
	dir := t.TempDir()
	if e := os.WriteFile(filepath.Join(dir, pendingPath), []byte("{"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := invoke(t, dir, "recover"); e == nil {
		t.Fatal("accepted corrupt journal")
	}
	if e := invoke(t, dir, "init"); e == nil {
		t.Fatal("ignored journal")
	}
}

func TestRecoveryAfterProcessExit(t *testing.T) {
	const key = "AGENTFORGE_RECOVERY_TEST_CHILD"
	if dir := os.Getenv(key); dir != "" {
		r, out, _ := pendingFixture(t, dir, nil)
		if e := write(r, "AGENTS.md", out["AGENTS.md"], false); e != nil {
			t.Fatal(e)
		}
		os.Exit(23)
	}
	dir := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestRecoveryAfterProcessExit$")
	cmd.Env = append(os.Environ(), key+"="+dir)
	output, e := cmd.CombinedOutput()
	ee, ok := e.(*exec.ExitError)
	if !ok || ee.ExitCode() != 23 {
		t.Fatalf("expected interrupted process exit 23: %v %s", e, output)
	}
	if e = invoke(t, dir, "verify"); e == nil {
		t.Fatal("incomplete install accepted")
	}
	if e = invoke(t, dir, "recover", "--dry-run"); e != nil {
		t.Fatal(e)
	}
	if e = invoke(t, dir, "recover"); e != nil {
		t.Fatal(e)
	}
	if e = invoke(t, dir, "verify"); e != nil {
		t.Fatal(e)
	}
}
func TestRecoverRejectsSymlinkedJournal(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.json")
	if e := os.WriteFile(outside, []byte("outside data"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(outside, filepath.Join(dir, pendingPath)); e != nil {
		t.Skip(e)
	}
	if e := invoke(t, dir, "recover"); e == nil {
		t.Fatal("accepted journal symlink")
	}
	b, e := os.ReadFile(outside)
	if e != nil || string(b) != "outside data" {
		t.Fatal("outside data modified", e)
	}
}

func TestAbortInitialInstall(t *testing.T) {
	dir := t.TempDir()
	r, out, _ := pendingFixture(t, dir, nil)
	if e := write(r, "AGENTS.md", out["AGENTS.md"], false); e != nil {
		t.Fatal(e)
	}
	putExtra(t, dir, "PROJECT.md", "local")
	if e := invoke(t, dir, "abort", "--dry-run"); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(filepath.Join(dir, "AGENTS.md")); e != nil {
		t.Fatal("preview modified file")
	}
	if e := invoke(t, dir, "abort"); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(filepath.Join(dir, "AGENTS.md")); !os.IsNotExist(e) {
		t.Fatal("canonical new file remains")
	}
	if _, e := os.Stat(filepath.Join(dir, pendingPath)); !os.IsNotExist(e) {
		t.Fatal("marker remains")
	}
	b, e := os.ReadFile(filepath.Join(dir, "PROJECT.md"))
	if e != nil || string(b) != "local" {
		t.Fatal("lost project data")
	}
	if e = invoke(t, dir, "init"); e != nil {
		t.Fatal(e)
	}
}
func TestAbortRejectsUnexpectedBytes(t *testing.T) {
	dir := t.TempDir()
	r, _, _ := pendingFixture(t, dir, nil)
	if e := write(r, "AGENTS.md", []byte("local"), false); e != nil {
		t.Fatal(e)
	}
	if e := invoke(t, dir, "abort"); e == nil {
		t.Fatal("accepted unexpected bytes")
	}
	b, e := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if e != nil || string(b) != "local" {
		t.Fatal("lost data", e)
	}
}

const oldReviewSkill = ".claude/skills/code-review/SKILL.md"
const newReviewSkill = ".claude/skills/agentforge-code-review/SKILL.md"

func TestRecoverAndAbortHistoricalRename(t *testing.T) {
	for _, cmd := range []string{"recover", "abort"} {
		t.Run(cmd, func(t *testing.T) {
			dir := t.TempDir()
			if e := installLegacyFixture(dir, "0.1.0-dev.4"); e != nil {
				t.Fatal(e)
			}
			before, e := os.ReadFile(filepath.Join(dir, lockPath))
			if e != nil {
				t.Fatal(e)
			}
			r, out, _ := pendingFixture(t, dir, before)
			if e = write(r, newReviewSkill, out[newReviewSkill], false); e != nil {
				t.Fatal(e)
			}
			if e = r.Remove(oldReviewSkill); e != nil {
				t.Fatal(e)
			}
			if e = invoke(t, dir, cmd, "--dry-run"); e != nil {
				t.Fatal(e)
			}
			if e = invoke(t, dir, cmd); e != nil {
				t.Fatal(e)
			}
			if e = invoke(t, dir, "verify"); e != nil {
				t.Fatal(e)
			}
			if cmd == "abort" {
				b, e := os.ReadFile(filepath.Join(dir, lockPath))
				if e != nil || !bytes.Equal(b, before) {
					t.Fatal("old lock not restored", e)
				}
				if _, e = os.Stat(filepath.Join(dir, newReviewSkill)); !os.IsNotExist(e) {
					t.Fatal("new skill remains")
				}
			}
			if cmd == "recover" {
				if _, e = os.Stat(filepath.Join(dir, oldReviewSkill)); !os.IsNotExist(e) {
					t.Fatal("old skill remains")
				}
			}
		})
	}
}
func TestRetirementPreservesLocalMetadata(t *testing.T) {
	dir := t.TempDir()
	if e := installLegacyFixture(dir, "0.1.0-dev.4"); e != nil {
		t.Fatal(e)
	}
	p := ".claude/skills/code-review/.DS_Store"
	putExtra(t, dir, p, "metadata")
	if e := invoke(t, dir, "update"); e == nil {
		t.Fatal("retired directory with local metadata accepted")
	}
	b, e := os.ReadFile(filepath.Join(dir, p))
	if e != nil || string(b) != "metadata" {
		t.Fatal("local metadata removed", e)
	}
}
