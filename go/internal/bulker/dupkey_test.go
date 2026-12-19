package bulker_test

import (
	"strings"
	"testing"

	"github.com/robusta-build/rb-compound/go/internal/bulker"
)

// FIX-AGENTITERTHREE-4: a story and its brainstorm carry the same pending key, as after a copying `update with brainstorm`.
func TestAKeyInTwoDocumentsWarnsAndTheBulkKeepsTheStorys(t *testing.T) {
	f := newFeature(t, map[string]string{
		"feat.story.md":      story("**Infix:** BULKER", section),
		"feat.brainstorm.md": "# Brainstorm\n\n**Infix:** BULKER\n" + section,
	})

	report := bulker.Gather(f.dir, markdown, f.opts())

	bulk := f.read("feat.bulk.md")
	if n := strings.Count(bulk, "OQ-BULKER-1"); n != 1 {
		t.Errorf("key kept %d times\n%s", n, bulk)
	}
	if !strings.Contains(bulk, "feat.story.md") || strings.Contains(bulk, "feat.brainstorm.md") {
		t.Errorf("the bulk does not keep the story's occurrence\n%s", bulk)
	}
	if len(report.Pending) != 1 {
		t.Errorf("pending %+v", report.Pending)
	}
	warned := false
	for _, w := range report.Warnings {
		warned = warned || (strings.Contains(w, "OQ-BULKER-1") && strings.Contains(w, "feat.brainstorm.md") && strings.Contains(w, "feat.story.md"))
	}
	if !warned {
		t.Errorf("no duplicate warning: %v", report.Warnings)
	}
}

func TestTheYamlFormKeepsAKeyOnceUnderTheStory(t *testing.T) {
	f := newFeature(t, map[string]string{
		"feat.story.md":      story("**Infix:** BULKER", section),
		"feat.brainstorm.md": "# Brainstorm\n\n**Infix:** BULKER\n" + section,
	})

	bulker.Gather(f.dir, yamlOnly, f.opts())

	entries := entriesOf(t, f.read("feat.bulk.yaml"))
	if len(entries) != 1 || entries[0]["source"] != "feat.story.md" {
		t.Errorf("%v", entries)
	}
}
