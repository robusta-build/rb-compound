// Package file doc — the deterministic check of a story or a design before the Boss commits it.
//
// Design: features/agent-iteration/agent-iteration.fix.md (FIX-AGENTITERATION-2)
//
// Design: features/agent-iteration-3/infix-grammar/infix-grammar.design.md
// Requirements: R-INFIXGRAMMAR-41
//
// Design: features/agent-iteration-3/__done/epic-done/epic-done.design.md
// Requirements: R-EPICDONE-82
package harness

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/robusta-build/rb-compound/go/internal/infix"
)

// DocFailure is one failed fact of one document.
type DocFailure struct {
	Doc    string
	Reason string
}

type docSection struct {
	name   string
	titles []string
}

var storySections = []docSection{
	{"Story", []string{"Story"}},
	{"Context & goal", []string{"Contexte & objectif", "Context & goal"}},
	{"Acceptance Criteria", []string{"Acceptance Criteria"}},
	{"Boundaries", []string{"Boundaries"}},
}

var designSections = []docSection{
	{"Goal", []string{"Goal"}},
	{"Boundaries", []string{"Boundaries"}},
	{"Requirements", []string{"Requirements"}},
	{"Acceptance Criteria", []string{"Acceptance Criteria"}},
}

var acKey = regexp.MustCompile(`AC-` + infix.Loose + `-[0-9]+`)

// CheckDoc returns the failed facts of a `*.story.md` or `*.design.md`; empty means pass.
// Sections are read as titles at line start (levels 2 and 3), outside fenced blocks.
// AC keys of HEAD absent from the file fail unless listed in dropped; a file absent from HEAD only gets the section check.
func CheckDoc(path string, dropped []string) ([]DocFailure, error) {
	var sections []docSection
	switch {
	case strings.HasSuffix(path, ".story.md"):
		sections = storySections
	case strings.HasSuffix(path, ".design.md"):
		sections = designSections
	default:
		return nil, fmt.Errorf("not a story or a design: %s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	text := string(data)
	titles := titlesOf(text)
	var failures []DocFailure
	fail := func(reason string) { failures = append(failures, DocFailure{Doc: path, Reason: reason}) }
	for _, s := range sections {
		if !hasAny(titles, s.titles) {
			fail("missing section " + s.name)
		}
	}
	reference, err := rawGit(filepath.Dir(path), "show", "HEAD:./"+filepath.Base(path))
	if err != nil {
		return failures, nil
	}
	skip := map[string]bool{}
	for _, k := range dropped {
		skip[k] = true
	}
	present := map[string]bool{}
	for _, k := range acKey.FindAllString(text, -1) {
		present[k] = true
	}
	seen := map[string]bool{}
	for _, k := range acKey.FindAllString(reference, -1) {
		if !present[k] && !skip[k] && !seen[k] {
			seen[k] = true
			fail("lost " + k)
		}
	}
	return failures, nil
}

func titlesOf(text string) map[string]bool {
	titles := map[string]bool{}
	fenced := false
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~") {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		for _, prefix := range []string{"## ", "### "} {
			if strings.HasPrefix(line, prefix) {
				titles[strings.TrimSpace(strings.TrimPrefix(line, prefix))] = true
			}
		}
	}
	return titles
}

func hasAny(titles map[string]bool, wanted []string) bool {
	for _, w := range wanted {
		if titles[w] {
			return true
		}
	}
	return false
}
