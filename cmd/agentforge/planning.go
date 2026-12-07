package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"

	forge "github.com/AbdullahZaher/agentforge"
)

func supportedVersion(v string) bool {
	return v == forge.Version || v == "0.1.0-dev.2" || v == "0.1.0-dev.3" || v == "0.1.0-dev.4"
}

var taskID = regexp.MustCompile(`^[A-Z][A-Z0-9_-]{0,63}$`)
var scopePath = regexp.MustCompile(`^[A-Za-z0-9._/-]+$`)

type task struct {
	ID         string   `json:"id"`
	Role       string   `json:"role"`
	Status     string   `json:"status"`
	Risk       string   `json:"risk"`
	DependsOn  []string `json:"depends_on"`
	Write      []string `json:"write"`
	Acceptance []string `json:"acceptance"`
}
type registry struct {
	Schema      int    `json:"schema"`
	MaxParallel int    `json:"max_parallel"`
	Tasks       []task `json:"tasks"`
}
type planningResult struct {
	Ready     []string `json:"ready"`
	Batch     []string `json:"suggested_parallel_batch"`
	Waiting   []string `json:"waiting"`
	Conflicts []string `json:"deferred_write_conflicts"`
}

func roleFile(role string) (string, error) {
	es, err := fs.ReadDir(forge.Library, "library/roles")
	if err != nil {
		return "", err
	}
	for _, e := range es {
		if strings.HasPrefix(e.Name(), role+"-") && !e.IsDir() {
			return managed + "roles/" + e.Name(), nil
		}
	}
	return "", fmt.Errorf("unknown role %q", role)
}
func printContext(l *lock, role string, w io.Writer) error {
	p, err := roleFile(role)
	if err != nil {
		return err
	}
	paths := []string{p}
	for _, p := range sorted(l.Files) {
		if strings.HasPrefix(p, managed+"core/") || strings.HasPrefix(p, managed+"profiles/") {
			paths = append(paths, p)
		}
	}
	return json.NewEncoder(w).Encode(struct {
		Role         string   `json:"role"`
		Managed      []string `json:"managed_context_paths"`
		ProjectOwned []string `json:"project_owned_context_needed"`
	}{role, paths, []string{"approved goals and non-goals", "architecture and contracts", "assigned work package", "relevant source, tests and evidence"}})
}
func scopeValid(s string) bool {
	if s == "." || !fs.ValidPath(s) || !scopePath.MatchString(s) {
		return false
	}
	parts := strings.Split(strings.ToLower(s), "/")
	for _, part := range parts {
		if strings.HasSuffix(part, ".") || strings.HasPrefix(part, ".agentforge-tmp-") || slices.Contains([]string{".git", ".agentforge", "agentforge.lock.json", ".agentforge-pending.json", "agents.md", "agents.override.md", "claude.md", "agents.local.md", "claude.local.md", "gemini.md", ".codex", ".claude", ".agents", ".github", ".mcp.json", ".cursor", ".cursorrules", ".windsurfrules", ".gitmodules", ".gitattributes", ".gitlab-ci.yml", ".husky", "codeowners"}, part) {
			return false
		}
	}
	if slices.Contains([]string{"security.md", "contributing.md"}, parts[len(parts)-1]) && (len(parts) == 1 || parts[0] == "docs") {
		return false
	}
	return true
}
func overlap(a, b string) bool {
	a, b = strings.ToLower(a), strings.ToLower(b)
	return a == b || strings.HasPrefix(a, b+"/") || strings.HasPrefix(b, a+"/")
}
func planRegistry(r registry) (planningResult, error) {
	out := planningResult{Ready: []string{}, Batch: []string{}, Waiting: []string{}, Conflicts: []string{}}
	if r.Schema != 1 || r.MaxParallel < 1 || r.MaxParallel > 16 || len(r.Tasks) > 1000 {
		return out, errors.New("invalid registry schema, task count or concurrency")
	}
	tasks := map[string]task{}
	for _, t := range r.Tasks {
		if !taskID.MatchString(t.ID) || tasks[t.ID].ID != "" {
			return out, fmt.Errorf("invalid or duplicate task ID %q", t.ID)
		}
		if _, err := roleFile(t.Role); err != nil {
			return out, err
		}
		if !slices.Contains([]string{"READY", "IN_PROGRESS", "BLOCKED", "DONE"}, t.Status) || !slices.Contains([]string{"low", "medium", "high", "critical"}, t.Risk) {
			return out, fmt.Errorf("invalid state/risk: %s", t.ID)
		}
		if len(t.Acceptance) == 0 || len(t.Write) > 128 || len(t.DependsOn) > 128 {
			return out, fmt.Errorf("missing acceptance or excessive scope: %s", t.ID)
		}
		for _, a := range t.Acceptance {
			if strings.TrimSpace(a) == "" {
				return out, fmt.Errorf("empty acceptance: %s", t.ID)
			}
		}
		if t.Role == "A11" && len(t.Write) > 0 {
			return out, fmt.Errorf("auditor cannot write: %s", t.ID)
		}
		for _, s := range t.Write {
			if !scopeValid(s) {
				return out, fmt.Errorf("invalid/protected write scope %q", s)
			}
		}
		tasks[t.ID] = t
	}
	state := map[string]int{}
	var visit func(string) error
	visit = func(id string) error {
		if state[id] == 1 {
			return fmt.Errorf("dependency cycle at %s", id)
		}
		if state[id] == 2 {
			return nil
		}
		t, ok := tasks[id]
		if !ok {
			return fmt.Errorf("unknown dependency %s", id)
		}
		state[id] = 1
		seen := map[string]bool{}
		for _, d := range t.DependsOn {
			if seen[d] {
				return fmt.Errorf("duplicate dependency in %s", id)
			}
			seen[d] = true
			if err := visit(d); err != nil {
				return err
			}
			if (t.Status == "DONE" || t.Status == "IN_PROGRESS") && tasks[d].Status != "DONE" {
				return fmt.Errorf("inconsistent dependency status: %s", id)
			}
		}
		state[id] = 2
		return nil
	}
	for _, id := range sorted(tasks) {
		if err := visit(id); err != nil {
			return out, err
		}
	}
	var active []string
	activeCount := 0
	conflicts := func(t task) bool {
		for _, a := range t.Write {
			for _, b := range active {
				if overlap(a, b) {
					return true
				}
			}
		}
		return false
	}
	for _, id := range sorted(tasks) {
		t := tasks[id]
		if t.Status == "IN_PROGRESS" {
			if conflicts(t) {
				return out, fmt.Errorf("overlapping in-progress scopes: %s", id)
			}
			active = append(active, t.Write...)
			activeCount++
		}
	}
	if activeCount > r.MaxParallel {
		return out, errors.New("in-progress tasks exceed concurrency limit")
	}
	for _, id := range sorted(tasks) {
		t := tasks[id]
		if t.Status != "READY" {
			continue
		}
		ready := true
		for _, d := range t.DependsOn {
			if tasks[d].Status != "DONE" {
				ready = false
			}
		}
		if !ready {
			out.Waiting = append(out.Waiting, id)
			continue
		}
		out.Ready = append(out.Ready, id)
		if conflicts(t) {
			out.Conflicts = append(out.Conflicts, id)
			continue
		}
		if activeCount+len(out.Batch) >= r.MaxParallel {
			continue
		}
		out.Batch = append(out.Batch, id)
		active = append(active, t.Write...)
	}
	return out, nil
}
func planFile(root *os.Root, p string, w io.Writer) error {
	if !fs.ValidPath(p) || path.Ext(p) != ".json" {
		return errors.New("task registry must be a project-relative JSON file")
	}
	b, err := read(root, p)
	if err != nil {
		return err
	}
	var r registry
	if err = decodeStrict(b, &r); err != nil {
		return err
	}
	out, err := planRegistry(r)
	if err != nil {
		return err
	}
	return json.NewEncoder(w).Encode(out)
}
