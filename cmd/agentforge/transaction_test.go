package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestApplyRollbackOnLockFailure(t *testing.T) {
	dir := t.TempDir()
	r, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := os.WriteFile(filepath.Join(dir, "existing.md"), []byte("before"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, lockPath), []byte("previous lock"), 0644); err != nil {
		t.Fatal(err)
	}
	out := map[string][]byte{"existing.md": []byte("after"), "new.md": []byte("new")}
	changes := map[string]bool{"existing.md": true, "new.md": false}
	fail := func(r *os.Root, p string, b []byte, replace bool) error {
		if p == lockPath {
			return errors.New("injected lock write failure")
		}
		return write(r, p, b, replace)
	}
	if err := applyChanges(r, out, changes, []byte("new lock"), true, true, fail); err == nil {
		t.Fatal("expected error")
	}
	for p, want := range map[string]string{"existing.md": "before", lockPath: "previous lock"} {
		b, err := os.ReadFile(filepath.Join(dir, p))
		if err != nil || string(b) != want {
			t.Fatalf("%s: %q %v", p, b, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "new.md")); !os.IsNotExist(err) {
		t.Fatal("new file not rolled back")
	}
}
func TestApplyRollbackOnFirstInstall(t *testing.T) {
	dir := t.TempDir()
	r, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	out := map[string][]byte{"first.md": []byte("one"), "second.md": []byte("two")}
	changes := map[string]bool{"first.md": false, "second.md": false}
	fail := func(r *os.Root, p string, b []byte, replace bool) error {
		if p == "second.md" {
			return errors.New("injected write failure")
		}
		return write(r, p, b, replace)
	}
	if err := applyChanges(r, out, changes, []byte("lock"), true, false, fail); err == nil {
		t.Fatal("expected error")
	}
	es, err := os.ReadDir(dir)
	if err != nil || len(es) != 0 {
		t.Fatal("partial install persisted", err)
	}
}
