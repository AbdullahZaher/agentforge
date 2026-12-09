package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	forge "github.com/AbdullahZaher/agentforge"
)

const lockPath = "agentforge.lock.json"

var adapters = []string{"generic", "codex", "claude", "manual"}

const managed = ".agentforge/managed/"
const entry = "# AgentForge instructions\n\nRead .agentforge/managed/core/ENGINEERING.md, SECURITY.md, ORCHESTRATION.md, QUALITY.md and CONTEXT.md (all in that core directory). Load only the assigned role, relevant profiles and task. Read existing project-owned architecture, requirements, security policies and commands; never invent missing facts. Use templates under .agentforge/managed/templates. Do not weaken existing policies. No production access or self-certification.\n"

type lock struct {
	Schema   int               `json:"schema"`
	Version  string            `json:"version"`
	Profiles []string          `json:"profiles"`
	Adapters []string          `json:"adapters"`
	Files    map[string]string `json:"files"`
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "agentforge:", err)
		os.Exit(1)
	}
}
func digest(b []byte) string { v := sha256.Sum256(b); return hex.EncodeToString(v[:]) }
func sorted[V any](m map[string]V) []string {
	k := make([]string, 0, len(m))
	for p := range m {
		k = append(k, p)
	}
	sort.Strings(k)
	return k
}
func profiles() ([]string, error) {
	es, e := fs.ReadDir(forge.Library, "library/profiles")
	if e != nil {
		return nil, e
	}
	var out []string
	for _, v := range es {
		if !v.IsDir() && strings.HasSuffix(v.Name(), ".md") {
			out = append(out, strings.TrimSuffix(v.Name(), ".md"))
		}
	}
	return out, nil
}
func selectNames(raw string, allowed []string) ([]string, error) {
	if raw == "" {
		return []string{}, nil
	}
	var out []string
	for _, v := range strings.Split(raw, ",") {
		if !slices.Contains(allowed, v) || slices.Contains(out, v) {
			return nil, fmt.Errorf("unknown or duplicate selection %q", v)
		}
		out = append(out, v)
	}
	sort.Strings(out)
	return out, nil
}
func validateSelection(ps, as []string) error {
	allowed, err := profiles()
	if err != nil {
		return err
	}
	p, err := selectNames(strings.Join(ps, ","), allowed)
	if err != nil || !slices.Equal(p, ps) {
		return errors.New("invalid or unsorted profiles")
	}
	a, err := selectNames(strings.Join(as, ","), adapters)
	if err != nil || !slices.Equal(a, as) || len(a) == 0 {
		return errors.New("invalid or unsorted adapters")
	}
	if slices.Contains(as, "manual") && len(as) != 1 {
		return errors.New("manual adapter must be selected alone")
	}
	n := 0
	for _, v := range []string{"standard", "high", "critical"} {
		if slices.Contains(ps, v) {
			n++
		}
	}
	if n > 1 {
		return errors.New("choose at most one assurance profile")
	}
	return nil
}
func render(ps, as []string) (map[string][]byte, error) {
	if e := validateSelection(ps, as); e != nil {
		return nil, e
	}
	out := map[string][]byte{}
	e := fs.WalkDir(forge.Library, "library", func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		rel := strings.TrimPrefix(p, "library/")
		if strings.HasPrefix(rel, "profiles/") && !slices.Contains(ps, strings.TrimSuffix(path.Base(rel), ".md")) {
			return nil
		}
		b, e := forge.Library.ReadFile(p)
		if e != nil {
			return e
		}
		if strings.HasPrefix(rel, "skills/") {
			if err := validateSkill(rel, b); err != nil {
				return err
			}
		}
		out[managed+rel] = b
		if strings.HasPrefix(rel, "roles/") {
			for p, content := range nativeRole(rel, b, as) {
				out[p] = content
			}
		}
		if strings.HasPrefix(rel, "skills/") {
			if slices.Contains(as, "codex") {
				out[".agents/"+rel] = b
			}
			if slices.Contains(as, "claude") {
				out[".claude/"+rel] = b
			}
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	if slices.Contains(as, "generic") || slices.Contains(as, "codex") {
		out["AGENTS.md"] = []byte(entry)
	}
	if slices.Contains(as, "claude") {
		out["CLAUDE.md"] = []byte(entry)
	}
	return out, nil
}

// check rejects symlinks and non-directory ancestors. Root-relative operations
// additionally constrain traversal. Concurrent hostile writers are unsupported.
func check(r *os.Root, p string) error {
	if !fs.ValidPath(p) || p == "." || strings.ContainsAny(p, "\\:") {
		return fmt.Errorf("invalid path %q", p)
	}
	parts := strings.Split(p, "/")
	for i := range parts {
		q := strings.Join(parts[:i+1], "/")
		st, e := r.Lstat(q)
		if errors.Is(e, fs.ErrNotExist) {
			return nil
		}
		if e != nil {
			return e
		}
		if st.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlink: %s", q)
		}
		if i < len(parts)-1 && !st.IsDir() {
			return fmt.Errorf("not a directory: %s", q)
		}
		if i == len(parts)-1 && !st.Mode().IsRegular() {
			return fmt.Errorf("not a regular file: %s", q)
		}
	}
	return nil
}
func read(r *os.Root, p string) ([]byte, error) {
	if e := check(r, p); e != nil {
		return nil, e
	}
	f, e := r.Open(p)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 4<<20+1))
	if e == nil && len(b) > 4<<20 {
		return nil, fmt.Errorf("file too large: %s", p)
	}
	return b, e
}
func validManaged(p string) bool {
	if !fs.ValidPath(p) || strings.ContainsAny(p, "\\:") {
		return false
	}
	if p == "AGENTS.md" || p == "CLAUDE.md" {
		return true
	}
	return strings.HasPrefix(p, managed) || strings.HasPrefix(p, ".agents/skills/") || strings.HasPrefix(p, ".claude/skills/") || strings.HasPrefix(p, ".codex/agents/") || strings.HasPrefix(p, ".claude/agents/")
}
func load(r *os.Root) (*lock, error) {
	b, e := read(r, lockPath)
	if errors.Is(e, fs.ErrNotExist) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	return parseLock(b)
}
func parseLock(b []byte) (*lock, error) {
	var l lock
	if e := decodeStrict(b, &l); e != nil {
		return nil, e
	}
	if l.Schema != 1 || !supportedVersion(l.Version) || len(l.Files) == 0 {
		return nil, errors.New("unsupported lock schema or version; use the original CLI to verify and review a migration")
	}
	if e := validateSelection(l.Profiles, l.Adapters); e != nil {
		return nil, e
	}
	for p, h := range l.Files {
		raw, e := hex.DecodeString(h)
		if !validManaged(p) || e != nil || len(raw) != 32 {
			return nil, fmt.Errorf("invalid lock entry %q", p)
		}
	}
	return &l, nil
}
func canonical(l *lock) (map[string][]byte, error) {
	if l == nil {
		return nil, errors.New("not installed")
	}
	expected, e := renderVersion(l.Version, l.Profiles, l.Adapters)
	if e != nil {
		return nil, e
	}
	if len(expected) != len(l.Files) {
		return nil, errors.New("lock inventory differs from embedded bundle")
	}
	for p, b := range expected {
		if l.Files[p] != digest(b) {
			return nil, fmt.Errorf("lock digest differs from embedded bundle: %s", p)
		}
	}
	return expected, nil
}
func verify(r *os.Root, l *lock) error {
	expected, e := canonical(l)
	if e != nil {
		return e
	}
	for _, p := range sorted(l.Files) {
		b, e := read(r, p)
		if e != nil {
			return fmt.Errorf("%s: %w", p, e)
		}
		if digest(b) != l.Files[p] {
			return fmt.Errorf("managed drift: %s", p)
		}
	}
	return verifyInventory(r, expected)
}
func write(r *os.Root, p string, b []byte, replace bool) error {
	if e := check(r, p); e != nil {
		return e
	}
	if d := path.Dir(p); d != "." {
		if e := r.MkdirAll(d, 0755); e != nil {
			return e
		}
	}
	// Stage complete synced bytes outside discovery roots. Link publishes a
	// new name exclusively; rename replaces an existing managed file.
	nonce := make([]byte, 16)
	if _, e := rand.Read(nonce); e != nil {
		return e
	}
	tmp := ".agentforge-tmp-" + hex.EncodeToString(nonce)
	f, e := r.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if e != nil {
		return e
	}
	defer r.Remove(tmp)
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e = errors.Join(e, ce); e != nil {
		return e
	}
	if !replace {
		return r.Link(tmp, p)
	}
	return r.Rename(tmp, p)
}
func install(r *os.Root, l *lock, ps, as []string, dry bool, w io.Writer) error {
	if l != nil {
		if e := verify(r, l); e != nil {
			return e
		}
	}
	out, e := render(ps, as)
	if e != nil {
		return e
	}
	next := lock{Schema: 1, Version: forge.Version, Profiles: ps, Adapters: as, Files: map[string]string{}}
	prior := map[string][]byte{}
	if l != nil {
		prior, e = canonical(l)
		if e != nil {
			return e
		}
	}
	retired, e := retirements(l, prior, out)
	if e != nil {
		return e
	}
	if e = checkRetired(r, retired); e != nil {
		return e
	}
	changes := map[string]bool{}
	for _, p := range sorted(out) {
		b, e := read(r, p)
		next.Files[p] = digest(out[p])
		if errors.Is(e, fs.ErrNotExist) {
			changes[p] = false
			continue
		}
		if e != nil {
			return e
		}
		if l == nil || l.Files[p] == "" {
			return fmt.Errorf("unmanaged conflict (even identical files require explicit manual integration): %s", p)
		}
		if bytes.Equal(b, out[p]) {
			continue
		}
		changes[p] = true
	}
	if e := verifyInventory(r, withRetired(out, retired)); e != nil {
		return e
	}
	lb, e := json.MarshalIndent(next, "", "  ")
	if e != nil {
		return e
	}
	lb = append(lb, '\n')
	old, e := read(r, lockPath)
	if e != nil && !errors.Is(e, fs.ErrNotExist) {
		return e
	}
	lockChange := !bytes.Equal(old, lb)
	for _, p := range sorted(changes) {
		action := "CREATE"
		if changes[p] {
			action = "UPDATE"
		}
		fmt.Fprintln(w, action, p)
	}
	for _, p := range sorted(retired) {
		fmt.Fprintln(w, "RETIRE", p)
	}
	if lockChange {
		fmt.Fprintln(w, "WRITE", lockPath)
	}
	if dry {
		fmt.Fprintln(w, "Dry run: no files written.")
		return nil
	}
	if len(changes) > 0 || lockChange {
		if e := beginPending(r, old, lb); e != nil {
			return e
		}
		if e := applyTransition(r, out, changes, retired, lb, lockChange, l != nil); e != nil {
			return fmt.Errorf("pending installation retained; run recover after inspection: %w", e)
		}
		if e := verify(r, &next); e != nil {
			return e
		}
		if e := r.Remove(pendingPath); e != nil {
			return fmt.Errorf("installation verified but pending marker remains: %w", e)
		}
	}
	if len(changes) == 0 && !lockChange {
		fmt.Fprintln(w, "Already synchronized; no changes.")
	} else {
		fmt.Fprintln(w, "Installed", len(out), "managed files; review the diff.")
	}
	return nil
}
func run(args []string, w io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprintln(w, "agentforge <init|update|sync|recover|abort|verify|status|detect|profiles|context|plan|version> [--root DIR] [--profiles LIST] [--adapters LIST] [--dry-run]")
		return nil
	}
	cmd := args[0]
	if cmd == "--version" || cmd == "-v" {
		if len(args) != 1 {
			return errors.New("unexpected arguments")
		}
		fmt.Fprintln(w, forge.Version)
		return nil
	}
	f := flag.NewFlagSet(cmd, flag.ContinueOnError)
	f.SetOutput(w)
	root := f.String("root", ".", "target directory")
	ps := f.String("profiles", "", "comma-separated profile names")
	as := f.String("adapters", "", "generic,codex,claude,manual")
	dry := f.Bool("dry-run", false, "preview without writing")
	role := f.String("role", "", "context role, e.g. A03")
	tasks := f.String("tasks", "work/tasks.json", "project-relative task registry")
	pin := f.String("expect-lock-sha256", "", "independently approved SHA-256 of the exact lock bytes")
	if e := f.Parse(args[1:]); e != nil {
		if errors.Is(e, flag.ErrHelp) {
			return nil
		}
		return e
	}
	if f.NArg() != 0 {
		return errors.New("unexpected arguments")
	}
	if (cmd == "recover" || cmd == "abort") && (*ps != "" || *as != "") {
		return errors.New("recovery uses the recorded selection")
	}
	if cmd != "init" && cmd != "sync" && cmd != "update" && cmd != "recover" && cmd != "abort" && (*ps != "" || *as != "" || *dry) {
		return errors.New("installation flags require init, sync or update")
	}
	if cmd != "context" && *role != "" {
		return errors.New("--role requires context")
	}
	if cmd != "plan" && *tasks != "work/tasks.json" {
		return errors.New("--tasks requires plan")
	}
	if *pin != "" && cmd != "verify" && cmd != "context" && cmd != "plan" {
		return errors.New("--expect-lock-sha256 requires verify, context or plan")
	}
	if cmd == "version" {
		fmt.Fprintln(w, forge.Version)
		return nil
	}
	allowed, e := profiles()
	if e != nil {
		return e
	}
	if cmd == "profiles" {
		fmt.Fprintln(w, strings.Join(allowed, "\n"))
		return nil
	}
	abs, e := filepath.Abs(*root)
	if e != nil {
		return e
	}
	r, e := os.OpenRoot(abs)
	if e != nil {
		return e
	}
	defer r.Close()
	if cmd == "detect" {
		markers := map[string]string{"go.mod": "go", "Cargo.toml": "rust", "package.json": "javascript", "tsconfig.json": "typescript", "pyproject.toml": "python", "next.config.js": "nextjs", "next.config.ts": "nextjs"}
		for _, p := range sorted(markers) {
			st, e := r.Lstat(p)
			if e == nil && st.Mode().IsRegular() {
				fmt.Fprintln(w, markers[p], p)
			}
		}
		fmt.Fprintln(w, "Hints only; confirm profiles and assurance manually.")
		return nil
	}
	if cmd == "recover" || cmd == "abort" {
		if _, e := r.Lstat(pendingPath); errors.Is(e, fs.ErrNotExist) {
			return errors.New("no pending installation")
		}
		if cmd == "abort" {
			return abortPending(r, *dry, w)
		}
		return recoverPending(r, *dry, w)
	}
	if _, e := r.Lstat(pendingPath); e == nil {
		return errors.New("pending installation: stop other agents and inspect recover --dry-run")
	} else if !errors.Is(e, fs.ErrNotExist) {
		return e
	}
	var l *lock
	if *pin == "" {
		l, e = load(r)
	} else {
		var b []byte
		b, e = read(r, lockPath)
		if e == nil {
			if digest(b) != *pin {
				return errors.New("lock bytes differ from independently approved SHA-256")
			}
			l, e = parseLock(b)
		}
	}
	if e != nil {
		return e
	}
	switch cmd {
	case "verify":
		if e = verify(r, l); e == nil {
			fmt.Fprintln(w, "Verified recorded adapter selection, canonical managed bytes and supported project-local inventory; not runtime resolution, selection authorization or source provenance.")
		}
		return e
	case "context":
		if e = verify(r, l); e != nil {
			return e
		}
		return printContext(l, *role, w)
	case "plan":
		if e = verify(r, l); e != nil {
			return e
		}
		return planFile(r, *tasks, w)
	case "status":
		if l == nil {
			fmt.Fprintln(w, "Not installed.")
			return nil
		}
		return json.NewEncoder(w).Encode(l)
	case "init", "update", "sync":
		if cmd != "init" && l == nil {
			return errors.New("not installed; use init")
		}
		p, e := selectNames(*ps, allowed)
		if e != nil {
			return e
		}
		a, e := selectNames(*as, adapters)
		if e != nil {
			return e
		}
		if *ps == "" && l != nil {
			p, e = selectNames(strings.Join(l.Profiles, ","), allowed)
			if e != nil {
				return e
			}
		}
		if *as == "" {
			a = []string{"generic"}
			if l != nil {
				a, e = selectNames(strings.Join(l.Adapters, ","), adapters)
				if e != nil {
					return e
				}
			}
		}
		count := 0
		for _, v := range []string{"standard", "high", "critical"} {
			if slices.Contains(p, v) {
				count++
			}
		}
		if count > 1 {
			return errors.New("choose at most one assurance profile")
		}
		return install(r, l, p, a, *dry, w)
	default:
		return fmt.Errorf("unknown command %q", cmd)
	}
}
