package db

import (
	"os"
	"path/filepath"
	"testing"
)

// Every skill the seed marks visible to a built-in agent must exist on disk:
// a typo in builtinSkillVisibility silently binds nothing, and the agent then
// never sees the skill the pack is supposed to provide.
func TestBuiltinSkillVisibilityTargetsExist(t *testing.T) {
	root := filepath.Join("..", "skills")
	for name, agents := range builtinSkillVisibility {
		if len(agents) == 0 {
			t.Errorf("skill %q has no agent binding", name)
		}
		md := filepath.Join(root, name, "SKILL.md")
		if _, err := os.Stat(md); err != nil {
			t.Errorf("skill %q is seeded but %s is missing: %v", name, md, err)
		}
	}
}

// The bug-bounty pack is the reason the pentest/worker agents can route a hunt;
// keep the routing skills and the methodology spine bound together.
func TestBuiltinSkillVisibilityCoversBugBountyPack(t *testing.T) {
	want := []string{
		"bug-bounty", "bb-methodology", "triage-validation", "report-writing",
		"evidence-hygiene", "security-arsenal", "recon-scope-triage",
		"redteam-mindset", "redteam-report-template", "bugcrowd-reporting",
		"hunt-access", "hunt-auth", "hunt-business-logic", "hunt-csrf",
		"hunt-info-disclosure", "hunt-idor", "hunt-misconfig",
		"hunt-open-redirect", "hunt-rce", "hunt-sqli", "hunt-xss",
	}
	for _, name := range want {
		agents, ok := builtinSkillVisibility[name]
		if !ok {
			t.Errorf("skill %q is not seeded", name)
			continue
		}
		for _, key := range []string{"pentest", "worker"} {
			found := false
			for _, a := range agents {
				if a == key {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("skill %q is not seeded for agent %q", name, key)
			}
		}
	}
}
