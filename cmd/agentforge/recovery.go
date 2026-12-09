package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	forge "github.com/AbdullahZaher/agentforge"
	"io"
	"io/fs"
	"os"
)

const pendingPath = ".agentforge-pending.json"

type pending struct {
	Schema int    `json:"schema"`
	Before []byte `json:"before"`
	After  []byte `json:"after"`
}

func beginPending(r *os.Root, before, after []byte) error {
	b, err := json.Marshal(pending{Schema: 1, Before: before, After: after})
	if err != nil {
		return err
	}
	return write(r, pendingPath, b, false)
}

// Recover only completes a known canonical transition. It does not delete
// files, accept partial bytes or restore arbitrary data from the journal.
func recoverPending(r *os.Root, dry bool, w io.Writer) error {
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
		return errors.New("recover with the same installer version that created the pending operation")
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
	if err = checkRetired(r, retired); err != nil {
		return err
	}
	current, err := read(r, lockPath)
	missing := errors.Is(err, fs.ErrNotExist)
	if err != nil && !missing {
		return err
	}
	if missing && len(j.Before) > 0 {
		return errors.New("previous lock missing; manual recovery required")
	}
	if !missing && !bytes.Equal(current, j.Before) && !bytes.Equal(current, j.After) {
		return errors.New("lock differs from pending operation; manual recovery required")
	}
	changes := map[string]bool{}
	for _, p := range sorted(desired) {
		data, err := read(r, p)
		if errors.Is(err, fs.ErrNotExist) {
			if _, ok := old[p]; ok {
				return fmt.Errorf("previous managed path missing: %s; manual recovery required", p)
			}
			changes[p] = false
			continue
		}
		if err != nil {
			return err
		}
		if bytes.Equal(data, desired[p]) {
			continue
		}
		if prior, ok := old[p]; !ok || !bytes.Equal(prior, data) {
			return fmt.Errorf("unexpected bytes at %s; manual recovery required", p)
		}
		changes[p] = true
	}
	if err = verifyInventory(r, withRetired(desired, retired)); err != nil {
		return err
	}
	for _, p := range sorted(changes) {
		fmt.Fprintln(w, "RECOVER", p)
	}
	for _, p := range sorted(retired) {
		fmt.Fprintln(w, "RETIRE", p)
	}
	lockChange := missing || !bytes.Equal(current, j.After)
	if lockChange {
		fmt.Fprintln(w, "WRITE", lockPath)
	}
	if dry {
		fmt.Fprintln(w, "Recovery preview; no files changed. Inspect the pending selection and Git diff before applying.")
		return nil
	}
	if err = applyTransition(r, desired, changes, retired, j.After, lockChange, !missing); err != nil {
		return err
	}
	if err = verify(r, next); err != nil {
		return err
	}
	if err = r.Remove(pendingPath); err != nil {
		return err
	}
	fmt.Fprintln(w, "Recovery completed; review Git diff.")
	return nil
}
