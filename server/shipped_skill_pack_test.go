package server

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Autumn-27/norma/skill"
)

// Every hunt-* skill is a router: its "Reference map" table must point at files
// that really exist, otherwise the agent follows a dead path and loses the
// technique library behind it.
func TestHuntSkillReferencesExist(t *testing.T) {
	root := filepath.Join("..", "skills")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Skipf("no shipped skills dir: %v", err)
	}
	row := regexp.MustCompile("(?m)^\\| `([^`]+\\.md)` \\|")
	found := 0
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), "hunt-") {
			continue
		}
		found++
		body, err := os.ReadFile(filepath.Join(root, e.Name(), "SKILL.md"))
		if err != nil {
			t.Errorf("%s: read SKILL.md: %v", e.Name(), err)
			continue
		}
		refs := row.FindAllStringSubmatch(string(body), -1)
		if len(refs) == 0 {
			t.Errorf("%s: no reference map rows", e.Name())
			continue
		}
		for _, m := range refs {
			p := filepath.Join(root, e.Name(), "references", m[1])
			if _, err := os.Stat(p); err != nil {
				t.Errorf("%s: reference %q missing: %v", e.Name(), m[1], err)
			}
		}
		if !strings.Contains(string(body), "${SKILL_DIR}") {
			t.Errorf("%s: router does not tell the agent how to read its references", e.Name())
		}
	}
	if found == 0 {
		t.Fatal("no hunt-* skills found")
	}
}

// The Skill tool's listing is rebuilt every turn with an 8000-char budget; past
// it the remaining skills degrade to name-only. Keep the shipped pack inside the
// budget so every description stays visible to the model.
func TestShippedSkillListingFitsBudget(t *testing.T) {
	const (
		maxSkillListingChars = 8000 // mirrors norma's skill.listing budget
		maxSkillDescChars    = 500  // mirrors norma's per-description clip
	)
	dir := filepath.Join("..", "skills")
	reg, err := skill.LoadDir(dir)
	if err != nil {
		t.Fatalf("LoadDir: %v", err)
	}
	used := 0
	namesOnly := false
	for _, s := range reg.List() {
		desc := s.Description
		if len(desc) > maxSkillDescChars {
			desc = desc[:maxSkillDescChars] + "…"
		}
		line := "\n- " + s.Name
		if !namesOnly {
			full := line + ": " + desc
			if used+len(full) > maxSkillListingChars {
				namesOnly = true
			} else {
				line = full
			}
		}
		used += len(line)
	}
	if namesOnly {
		t.Fatalf("skill listing exceeded %d chars: some descriptions degrade to name-only (used %d)", maxSkillListingChars, used)
	}
}

// The pack must not name skills that are not installed: an agent that follows
// such a name burns a turn on an unknown-skill error.
func TestInstalledSkillsDoNotReferenceMissingPackSkills(t *testing.T) {
	root := filepath.Join("..", "skills")
	installed := map[string]bool{}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Skipf("no shipped skills dir: %v", err)
	}
	for _, e := range entries {
		if e.IsDir() {
			installed[e.Name()] = true
		}
	}
	// Names that appear in the imported methodology documents and are known not
	// to exist here. Each must be covered by the "Installed skill pack" note.
	missing := []string{"hunt-dispatch", "web2-recon", "offensive-osint", "hunt-ssrf", "hunt-graphql", "hunt-ssti", "hunt-spa-api", "hunt-llm-ai"}
	for name := range installed {
		body, err := os.ReadFile(filepath.Join(root, name, "SKILL.md"))
		if err != nil {
			continue
		}
		text := string(body)
		for _, m := range missing {
			if strings.Contains(text, "`"+m+"`") && !strings.Contains(text, "is not\ninstalled") {
				t.Errorf("%s references %q without the installed-pack note", name, m)
			}
		}
	}
}
