package main

import (
	"errors"
	"fmt"
	"os"
)

// applyChanges rolls back successful writes if a later write fails.
// It is not a crash-recovery journal; use an exclusive trusted worktree.
type fileWriter func(*os.Root, string, []byte, bool) error

type undoEntry struct {
	path    string
	existed bool
	before  []byte
}

func applyChanges(r *os.Root, out map[string][]byte, changes map[string]bool, lockBytes []byte, lockChange, lockExists bool, writer fileWriter) error {
	undo := make([]undoEntry, 0, len(changes)+1)
	apply := func(p string, b []byte, exists bool) error {
		u := undoEntry{path: p, existed: exists}
		if exists {
			var err error
			u.before, err = read(r, p)
			if err != nil {
				return err
			}
		}
		if err := writer(r, p, b, exists); err != nil {
			return err
		}
		undo = append(undo, u)
		return nil
	}
	rollback := func(cause error) error {
		var rollbackErr error
		for i := len(undo) - 1; i >= 0; i-- {
			u := undo[i]
			var err error
			if u.existed {
				err = write(r, u.path, u.before, true)
			} else {
				err = r.Remove(u.path)
			}
			if err != nil {
				rollbackErr = errors.Join(rollbackErr, fmt.Errorf("%s: %w", u.path, err))
			}
		}
		if rollbackErr != nil {
			return errors.Join(fmt.Errorf("installation failed: %w", cause), fmt.Errorf("rollback incomplete; inspect working tree: %w", rollbackErr))
		}
		return fmt.Errorf("installation failed; completed writes rolled back (inspect working tree): %w", cause)
	}
	for _, p := range sorted(changes) {
		if err := apply(p, out[p], changes[p]); err != nil {
			return rollback(err)
		}
	}
	if lockChange {
		if err := apply(lockPath, lockBytes, lockExists); err != nil {
			return rollback(err)
		}
	}
	return nil
}
