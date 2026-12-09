package main

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const namespacePrefix = "agentforge-"

// Frozen migration allowlist, not a wildcard permitting arbitrary removal.
var historicalSkills = []string{
	"bug-fixing", "ci-remediation", "code-review", "database-migration", "handoff",
	"performance-analysis", "release-certification", "repository-analysis", "security-audit", "test-generation",
}

var skillID = regexp.MustCompile(`^agentforge-[a-z0-9]+(-[a-z0-9]+)*$`)

// Enforce identical directory and frontmatter identity at render time.
func validateSkill(rel string, b []byte) error {
	parts := strings.Split(rel, "/")
	if len(parts) != 3 || parts[0] != "skills" || parts[2] != "SKILL.md" || len(parts[1]) > 64 || !skillID.MatchString(parts[1]) {
		return fmt.Errorf("invalid namespaced skill path: %s", rel)
	}
	header, ok := strings.CutPrefix(string(b), "---\n")
	if !ok {
		return fmt.Errorf("missing skill frontmatter: %s", rel)
	}
	header, _, ok = strings.Cut(header, "\n---\n")
	if !ok {
		return fmt.Errorf("unterminated skill frontmatter: %s", rel)
	}
	count := 0
	for _, line := range strings.Split(header, "\n") {
		if strings.HasPrefix(line, "name:") {
			count++
			if line != "name: "+parts[1] {
				return fmt.Errorf("skill identity differs from directory: %s", rel)
			}
		}
	}
	if count != 1 {
		return fmt.Errorf("expected exactly one skill name: %s", rel)
	}
	return nil
}

// Map only frozen historical skill paths to a single namespaced successor.
func historicalSkillRename(p string, b []byte) (string, []byte, bool) {
	for _, root := range []string{managed + "skills/", ".agents/skills/", ".claude/skills/"} {
		rel, ok := strings.CutPrefix(p, root)
		if !ok {
			continue
		}
		name, ok := strings.CutSuffix(rel, "/SKILL.md")
		if !ok || !slices.Contains(historicalSkills, name) {
			return "", nil, false
		}
		from := []byte("name: " + name + "\n")
		if bytes.Count(b, from) != 1 {
			return "", nil, false
		}
		to := []byte("name: " + namespacePrefix + name + "\n")
		return root + namespacePrefix + rel, bytes.Replace(b, from, to, 1), true
	}
	return "", nil, false
}
