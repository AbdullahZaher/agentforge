package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func invoke(t *testing.T, dir, cmd string, args ...string) error {
	t.Helper()
	return run(append([]string{cmd, "--root", dir}, args...), new(bytes.Buffer))
}
func TestInstallVerifyIdempotent(t *testing.T) {
	dir := t.TempDir()
	args := []string{"--profiles", "go,high", "--adapters", "generic,codex,claude"}
	if e := invoke(t, dir, "init", append(args, "--dry-run")...); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(filepath.Join(dir, lockPath)); !os.IsNotExist(e) {
		t.Fatal("dry run wrote files")
	}
	if e := invoke(t, dir, "init", args...); e != nil {
		t.Fatal(e)
	}
	before, e := os.ReadFile(filepath.Join(dir, lockPath))
	if e != nil {
		t.Fatal(e)
	}
	if e = invoke(t, dir, "sync"); e != nil {
		t.Fatal(e)
	}
	after, e := os.ReadFile(filepath.Join(dir, lockPath))
	if e != nil || !bytes.Equal(before, after) {
		t.Fatal("lock changed", e)
	}
	if e = invoke(t, dir, "verify"); e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{"AGENTS.md", "CLAUDE.md", ".agents/skills/agentforge-code-review/SKILL.md", ".claude/skills/agentforge-code-review/SKILL.md", ".agentforge/managed/profiles/go.md"} {
		if _, e = os.Stat(filepath.Join(dir, p)); e != nil {
			t.Fatal(e)
		}
	}
	if _, e = os.Stat(filepath.Join(dir, ".agentforge/managed/profiles/rust.md")); !os.IsNotExist(e) {
		t.Fatal("unselected profile installed")
	}
}
func TestUnmanagedConflict(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "AGENTS.md")
	if e := os.WriteFile(p, []byte("local"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := invoke(t, dir, "init"); e == nil {
		t.Fatal("overwrote existing")
	}
	b, _ := os.ReadFile(p)
	if string(b) != "local" {
		t.Fatal("changed local")
	}
	if _, e := os.Stat(filepath.Join(dir, ".agentforge")); !os.IsNotExist(e) {
		t.Fatal("preflight mutated directory")
	}
}
func TestDrift(t *testing.T) {
	dir := t.TempDir()
	if e := invoke(t, dir, "init"); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte("changed"), 0600); e != nil {
		t.Fatal(e)
	}
	for _, c := range []string{"verify", "update"} {
		if e := invoke(t, dir, c); e == nil {
			t.Fatal("accepted drift", c)
		}
	}
}
func TestInvalidProfiles(t *testing.T) {
	for _, p := range []string{"../go", "go,go", "high,critical", "missing"} {
		if e := invoke(t, t.TempDir(), "init", "--profiles", p); e == nil {
			t.Fatal("accepted", p)
		}
	}
}
func TestSymlink(t *testing.T) {
	dir := t.TempDir()
	outside := t.TempDir()
	if e := os.Symlink(outside, filepath.Join(dir, ".agentforge")); e != nil {
		t.Skip(e)
	}
	if e := invoke(t, dir, "init"); e == nil {
		t.Fatal("accepted symlink")
	}
	es, e := os.ReadDir(outside)
	if e != nil || len(es) != 0 {
		t.Fatal("wrote outside root", e)
	}
}
func TestRemovalBlocked(t *testing.T) {
	dir := t.TempDir()
	if e := invoke(t, dir, "init", "--profiles", "go,postgresql"); e != nil {
		t.Fatal(e)
	}
	if e := invoke(t, dir, "update", "--profiles", "go"); e == nil {
		t.Fatal("accepted removal")
	}
}
func TestLocalFactsPreserved(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "PROJECT.md")
	if e := os.WriteFile(p, []byte("local facts"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := invoke(t, dir, "init"); e != nil {
		t.Fatal(e)
	}
	b, _ := os.ReadFile(p)
	if string(b) != "local facts" {
		t.Fatal("local facts changed")
	}
}

func TestForgedLockRejected(t *testing.T) {
	dir := t.TempDir()
	if e := invoke(t, dir, "init"); e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(dir, "AGENTS.md")
	changed := []byte("malicious modified instruction")
	if e := os.WriteFile(p, changed, 0600); e != nil {
		t.Fatal(e)
	}
	lp := filepath.Join(dir, lockPath)
	b, e := os.ReadFile(lp)
	if e != nil {
		t.Fatal(e)
	}
	var l lock
	if e = json.Unmarshal(b, &l); e != nil {
		t.Fatal(e)
	}
	l.Files["AGENTS.md"] = digest(changed)
	b, e = json.Marshal(l)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(lp, b, 0600); e != nil {
		t.Fatal(e)
	}
	if e = invoke(t, dir, "verify"); e == nil {
		t.Fatal("accepted forged digest")
	}
}
func TestIncompleteLockRejected(t *testing.T) {
	dir := t.TempDir()
	if e := invoke(t, dir, "init"); e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(dir, lockPath)
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	var l lock
	if e = json.Unmarshal(b, &l); e != nil {
		t.Fatal(e)
	}
	delete(l.Files, "AGENTS.md")
	b, e = json.Marshal(l)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(p, b, 0600); e != nil {
		t.Fatal(e)
	}
	if e = invoke(t, dir, "verify"); e == nil {
		t.Fatal("accepted incomplete lock")
	}
}
func TestManualPreservesEntrypoint(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "AGENTS.md")
	if e := os.WriteFile(p, []byte("existing rules"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := invoke(t, dir, "init", "--adapters", "manual"); e != nil {
		t.Fatal(e)
	}
	if e := invoke(t, dir, "verify"); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(p)
	if e != nil || string(b) != "existing rules" {
		t.Fatal("entry point changed", e)
	}
}
func TestIdenticalUnmanagedNotAdopted(t *testing.T) {
	dir := t.TempDir()
	if e := os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte(entry), 0600); e != nil {
		t.Fatal(e)
	}
	if e := invoke(t, dir, "init"); e == nil {
		t.Fatal("silently adopted unmanaged file")
	}
}
func TestInvalidLockVersion(t *testing.T) {
	dir := t.TempDir()
	if e := invoke(t, dir, "init"); e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(dir, lockPath)
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	var l lock
	if e = json.Unmarshal(b, &l); e != nil {
		t.Fatal(e)
	}
	l.Version = "unknown-version"
	b, e = json.Marshal(l)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(p, b, 0600); e != nil {
		t.Fatal(e)
	}
	if e = invoke(t, dir, "update"); e == nil {
		t.Fatal("accepted unknown version")
	}
}
func TestManualExclusive(t *testing.T) {
	if e := invoke(t, t.TempDir(), "init", "--adapters", "manual,codex"); e == nil {
		t.Fatal("accepted conflicting adapters")
	}
}
func TestDryRunOnConflict(t *testing.T) {
	dir := t.TempDir()
	if e := os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte("local"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := invoke(t, dir, "init", "--dry-run"); e == nil {
		t.Fatal("dry run missed conflict")
	}
}

func TestVersionAndHelpAliases(t *testing.T) {
	for _, args := range [][]string{{"-h"}, {"--help"}, {"--version"}, {"-v"}, {"init", "--help"}} {
		if e := run(args, new(bytes.Buffer)); e != nil {
			t.Fatal(args, e)
		}
	}
}
func TestAtomicExclusiveWrite(t *testing.T) {
	dir := t.TempDir()
	r, e := os.OpenRoot(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	if e = write(r, "file", []byte("original"), false); e != nil {
		t.Fatal(e)
	}
	if e = write(r, "file", []byte("replace"), false); e == nil {
		t.Fatal("exclusive publication overwrote existing file")
	}
	b, e := os.ReadFile(filepath.Join(dir, "file"))
	if e != nil || string(b) != "original" {
		t.Fatal("content changed", e)
	}
	es, e := os.ReadDir(dir)
	if e != nil || len(es) != 1 {
		t.Fatal("staging file left after ordinary failure", e)
	}
}

func TestApprovedLockPin(t *testing.T) {
	dir := t.TempDir()
	if e := invoke(t, dir, "init", "--adapters", "claude"); e != nil {
		t.Fatal(e)
	}
	original, e := os.ReadFile(filepath.Join(dir, lockPath))
	if e != nil {
		t.Fatal(e)
	}
	if e = invoke(t, dir, "verify", "--expect-lock-sha256", digest(original)); e != nil {
		t.Fatal(e)
	}
	if e = invoke(t, dir, "context", "--role", "A11", "--expect-lock-sha256", digest(original)); e != nil {
		t.Fatal(e)
	}
	// Even an otherwise valid alternate selection must not satisfy an
	// independently pinned lock. No source or role is modified here.
	other := t.TempDir()
	if e = invoke(t, other, "init", "--adapters", "manual"); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(other, lockPath))
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(dir, lockPath), b, 0600); e != nil {
		t.Fatal(e)
	}
	if e = invoke(t, dir, "verify", "--expect-lock-sha256", digest(original)); e == nil {
		t.Fatal("accepted changed approved selection")
	}
}
