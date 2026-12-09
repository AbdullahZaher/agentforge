package main

import (
	"bytes"
	"errors"
	"fmt"
	forge "github.com/AbdullahZaher/agentforge"
	"io"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"
)

// Abort is explicit and limited to intact canonical states from the pending
// transition. The journal is not authenticated: inspect the recorded selection
// and use only an exclusive trusted worktree. No arbitrary file deletion.
func abortPending(r *os.Root, dry bool, w io.Writer) error {
	b, err := read(r, pendingPath)
	if err != nil {
		return err
	}
	var j pending
	if err = decodeStrict(b, &j); err != nil {
		return err
	}
	if j.Schema != 1 {
		return errors.New("unknown pending schema")
	}
	next, err := parseLock(j.After)
	if err != nil {
		return err
	}
	if next.Version != forge.Version {
		return errors.New("abort with original installer version")
	}
	desired, err := canonical(next)
	if err != nil {
		return err
	}
	old := map[string][]byte{}
	var prev *lock
	if len(j.Before) > 0 {
		prev, err = parseLock(j.Before)
		if err != nil {
			return err
		}
		old, err = canonical(prev)
		if err != nil {
			return err
		}
	}
	retired, err := retirements(prev, old, desired)
	if err != nil {
		return err
	}
	union := withRetired(desired, retired)
	if err = verifyInventory(r, union); err != nil {
		return err
	}
	current, err := read(r, lockPath)
	missing := errors.Is(err, fs.ErrNotExist)
	if err != nil && !missing {
		return err
	}
	if missing && prev != nil {
		return errors.New("previous lock missing; manual restoration required")
	}
	if !missing && !bytes.Equal(current, j.Before) && !bytes.Equal(current, j.After) {
		return errors.New("unexpected lock; manual restoration required")
	}
	restore := map[string]bool{}
	remove := map[string]bool{}
	for _, p := range sorted(union) {
		b, e := read(r, p)
		prior, had := old[p]
		if errors.Is(e, fs.ErrNotExist) {
			if had {
				if _, ok := retired[p]; !ok {
					return fmt.Errorf("missing previous managed file %s", p)
				}
				restore[p] = false
			}
			continue
		}
		if e != nil {
			return e
		}
		if had && bytes.Equal(b, prior) {
			continue
		}
		if target, ok := desired[p]; !ok || !bytes.Equal(b, target) {
			return fmt.Errorf("unexpected bytes at %s; manual restoration required", p)
		}
		if had {
			restore[p] = true
		} else {
			remove[p] = true
		}
	}
	// Empty directories from a new installation are harmless, but on an
	// existing install remove only newly introduced empty managed dirs.
	dirs := map[string]bool{}
	oldDirs := map[string]bool{}
	for p := range old {
		for d := path.Dir(p); d != "."; d = path.Dir(d) {
			oldDirs[d] = true
		}
	}
	for p := range desired {
		for d := path.Dir(p); d != "."; d = path.Dir(d) {
			if !oldDirs[d] && strings.Contains(d, "/") {
				dirs[d] = true
			}
		}
	}
	order := sorted(dirs)
	sort.Slice(order, func(i, j int) bool {
		return len(order[i]) > len(order[j]) || (len(order[i]) == len(order[j]) && order[i] < order[j])
	})
	// Preflight any directory that must disappear: local metadata is
	// preserved, so refuse abort if it would prevent restoring old inventory.
	for _, d := range order {
		es, e := fs.ReadDir(r.FS(), d)
		if errors.Is(e, fs.ErrNotExist) {
			continue
		}
		if e != nil {
			return e
		}
		for _, entry := range es {
			p := path.Join(d, entry.Name())
			if !dirs[p] && !remove[p] {
				return fmt.Errorf("local entry in newly introduced directory %s; move to backup before abort", p)
			}
		}
	}
	for _, p := range sorted(restore) {
		fmt.Fprintln(w, "RESTORE", p)
	}
	for _, p := range sorted(remove) {
		fmt.Fprintln(w, "REMOVE canonical new file", p)
	}
	fmt.Fprintln(w, "RESTORE previous lock and clear pending marker")
	if dry {
		return nil
	}
	for _, p := range sorted(restore) {
		if err = write(r, p, old[p], restore[p]); err != nil {
			return err
		}
	}
	for _, p := range sorted(remove) {
		if err = r.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	for _, d := range order {
		if err = r.Remove(d); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	if prev == nil {
		if !missing {
			if err = r.Remove(lockPath); err != nil {
				return err
			}
		}
	} else {
		if !bytes.Equal(current, j.Before) {
			if err = write(r, lockPath, j.Before, true); err != nil {
				return err
			}
		}
		if err = verify(r, prev); err != nil {
			return err
		}
	}
	if err = r.Remove(pendingPath); err != nil {
		return err
	}
	fmt.Fprintln(w, "Aborted intact transition; review Git diff.")
	return nil
}
