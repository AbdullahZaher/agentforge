package main

import (
	"bytes"
	"errors"
	"fmt"
	forge "github.com/AbdullahZaher/agentforge"
	"io/fs"
	"os"
	"path"
)

const oldReviewSkill = ".claude/skills/code-review/SKILL.md"
const newReviewSkill = ".claude/skills/agentforge-code-review/SKILL.md"

func namespacedReview(b []byte) []byte {
	return bytes.Replace(b, []byte("name: code-review\n"), []byte("name: agentforge-code-review\n"), 1)
}

// Only this explicitly supported historical rename may retire a file.
// All other managed removals remain prohibited.
func retirements(prev *lock, old, desired map[string][]byte) (map[string][]byte, error) {
	out := map[string][]byte{}
	for _, p := range sorted(old) {
		if _, ok := desired[p]; ok {
			continue
		}
		if prev == nil || prev.Version == forge.Version || p != oldReviewSkill || !bytes.Equal(desired[newReviewSkill], namespacedReview(old[p])) {
			return nil, fmt.Errorf("managed removal requires manual migration: %s", p)
		}
		out[p] = old[p]
	}
	return out, nil
}

func withRetired(desired, retired map[string][]byte) map[string][]byte {
	out := make(map[string][]byte, len(desired)+len(retired))
	for p, b := range desired {
		out[p] = b
	}
	for p, b := range retired {
		out[p] = b
	}
	return out
}

// Retired directory must have no unrelated entries, even metadata.
// Never remove a directory tree recursively.
func checkRetired(r *os.Root, retired map[string][]byte) error {
	for p, b := range retired {
		got, err := read(r, p)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err == nil && !bytes.Equal(got, b) {
			return fmt.Errorf("retired file drift: %s", p)
		}
		dir := path.Dir(p)
		st, err := r.Lstat(dir)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("invalid retired directory: %s", dir)
		}
		es, err := fs.ReadDir(r.FS(), dir)
		if err != nil {
			return err
		}
		for _, e := range es {
			if e.Name() != path.Base(p) {
				return fmt.Errorf("retired directory contains local entry: %s; move it to reviewed backup first", dir)
			}
		}
	}
	return nil
}
func removeRetired(r *os.Root, retired map[string][]byte) error {
	if err := checkRetired(r, retired); err != nil {
		return err
	}
	for _, p := range sorted(retired) {
		if err := r.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err := r.Remove(path.Dir(p)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

func applyTransition(r *os.Root, desired map[string][]byte, changes map[string]bool, retired map[string][]byte, lb []byte, lockChange, lockExists bool) error {
	if len(retired) == 0 {
		return applyChanges(r, desired, changes, lb, lockChange, lockExists, write)
	}
	// A pending marker already exists. Complete new bytes, retire only
	// the known canonical legacy skill, then publish the new lock.
	// Any interruption is an intact-state roll-forward or explicit abort.
	if err := applyChanges(r, desired, changes, nil, false, false, write); err != nil {
		return err
	}
	if err := removeRetired(r, retired); err != nil {
		return err
	}
	if lockChange {
		return write(r, lockPath, lb, lockExists)
	}
	return nil
}
