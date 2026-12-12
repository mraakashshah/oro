package main

import (
	"os"
	"strings"
	"testing"
)

func TestREADMEContainsReferencesSection(t *testing.T) {
	content, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatalf("Failed to read README.md: %v", err)
	}

	_, references, found := strings.Cut(string(content), "\n## References\n")
	if !found {
		t.Fatal("README.md missing ## References section")
	}
	references, _, _ = strings.Cut(references, "\n## ")

	requiredLinks := map[string]string{
		"Garry Tan - gstack":             "https://github.com/garrytan/gstack",
		"Cursor - pstack":                "https://github.com/cursor/plugins/tree/main/pstack",
		"Teresa Torres - Context Rot":    "https://www.producttalk.org/context-rot/",
		"Every's Compound Engineering":   "https://every.to/guides/compound-engineering",
		"Continuous Claude v3":           "https://github.com/parcadei/Continuous-Claude-v3",
		"Continuous Claude V4.7":         "https://github.com/parcadei/ContinuousClaudeV4.7",
		"Obra - Superpowers":             "https://github.com/obra/superpowers",
		"mikeyobrien/ralph-orchestrator": "https://github.com/mikeyobrien/ralph-orchestrator",
		"Factory AI - Missions":          "https://docs.factory.com/missions/overview",
		"mastra-ai/template-factory":     "https://github.com/mastra-ai/template-factory",
		"snarktank/ralph":                "https://github.com/snarktank/ralph",
	}
	for name, url := range requiredLinks {
		link := "[" + name + "](" + url + ")"
		if !strings.Contains(references, link) {
			t.Errorf("README.md References missing %s", link)
		}
	}
}

func TestNoBdInstallInstructions(t *testing.T) {
	docs := []string{
		"docs/INSTALL.md",
		"README.md",
		"docs/dev-setup.md",
	}

	for _, path := range docs {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("Failed to read %s: %v", path, err)
		}

		text := string(content)
		forbidden := []string{
			"bd CLI",
			"`bd ",
			"bd version",
			"brew install beads",
			"Beads issue tracker",
			"pinned bd",
		}
		for _, phrase := range forbidden {
			if strings.Contains(text, phrase) {
				t.Errorf("%s contains operator-facing bd instruction/reference %q", path, phrase)
			}
		}

		if path != "docs/dev-setup.md" && !strings.Contains(text, "oro task") {
			t.Errorf("%s must reference native oro task operator workflows", path)
		}
	}
}

func TestDocsREADMEHandoffsAreRenders(t *testing.T) {
	content, err := os.ReadFile("docs/README.md")
	if err != nil {
		t.Fatalf("Failed to read docs/README.md: %v", err)
	}

	text := string(content)
	required := []string{
		"`handoffs/` - legacy generated handoff snapshots",
		"`oro handoff`",
		"renders, not stored artifacts",
		"no longer maintained as canonical session state",
	}
	for _, phrase := range required {
		if !strings.Contains(text, phrase) {
			t.Errorf("docs/README.md missing render-based handoff guidance %q", phrase)
		}
	}

	forbidden := []string{
		"`handoffs/` - generated session handoff state",
		"Keep generated handoff snapshots under `handoffs/`",
	}
	for _, phrase := range forbidden {
		if strings.Contains(text, phrase) {
			t.Errorf("docs/README.md still contains stored handoff guidance %q", phrase)
		}
	}
}
