package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativeRoles(t *testing.T) {
	dir := t.TempDir()
	if err := invoke(t, dir, "init", "--adapters", "codex,claude"); err != nil {
		t.Fatal(err)
	}
	for _, adapter := range []string{".codex/agents", ".claude/agents"} {
		entries, err := os.ReadDir(filepath.Join(dir, adapter))
		if err != nil || len(entries) != 11 {
			t.Fatalf("%s: got %d entries, err %v", adapter, len(entries), err)
		}
	}
	b, err := os.ReadFile(filepath.Join(dir, ".claude/agents/agentforge-a11-auditor.md"))
	if err != nil || !strings.Contains(string(b), "tools: Read, Grep, Glob\n") {
		t.Fatal("auditor tool list missing", err)
	}
	b, err = os.ReadFile(filepath.Join(dir, ".codex/agents/agentforge-a11-auditor.toml"))
	if err != nil || !strings.Contains(string(b), "developer_instructions = ") || strings.Contains(string(b), "sandbox_mode =") {
		t.Fatal("invalid Codex auditor definition", err)
	}
	if err := invoke(t, dir, "verify"); err != nil {
		t.Fatal(err)
	}
}
func TestNativeRoleConflict(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, ".codex/agents/agentforge-a01-orchestrator.toml")
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("local role"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := invoke(t, dir, "init", "--adapters", "codex"); err == nil {
		t.Fatal("overwrote native role")
	}
	b, err := os.ReadFile(p)
	if err != nil || string(b) != "local role" {
		t.Fatal("role changed", err)
	}
}
