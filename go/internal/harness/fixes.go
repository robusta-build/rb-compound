// Package file fixes — the open fix entries of an epic and the stories submitted with fix.
//
// Design: features/agent-iteration/submit-with-fix/submit-with-fix.design.md
// Requirements: R-SUBMITFIX-41, R-SUBMITFIX-61
//
// Design: features/agent-iteration-3/infix-grammar/infix-grammar.design.md
// Requirements: R-INFIXGRAMMAR-41
package harness

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/robusta-build/rb-compound/go/internal/frontmatter"
	"github.com/robusta-build/rb-compound/go/internal/infix"
)

// FixEntry is one entry of a fix document; Line is the 1-based line of its head.
type FixEntry struct {
	Key  string
	Open bool
	Line int
}

// SubmittedWithFix is an open key named by the Decisions of a SUBMITTED or LANDED story.
type SubmittedWithFix struct {
	Story   string
	Key     string
	NoEntry bool
}

// ErrInvalidFixPath is wrapped with the path: absent, unreadable, or neither an epic nor a story.
var ErrInvalidFixPath = errors.New("not an epic, an epic directory or a story")

var (
	fixHead      = regexp.MustCompile(`^## (FIX-` + infix.Loose + `-[0-9]+)\b`)
	submittedFix = regexp.MustCompile(`submitted with fix (FIX-` + infix.Loose + `-[0-9]+)`)
	fixSuffix    = ".fix.md"
)

// ReadFixDocument lists the entries in document order; an entry is open when its `- Fixed:` line is empty or missing.
func ReadFixDocument(text string) []FixEntry {
	var entries []FixEntry
	for i, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if m := fixHead.FindStringSubmatch(line); m != nil {
			entries = append(entries, FixEntry{Key: m[1], Open: true, Line: i + 1})
			continue
		}
		if value, found := strings.CutPrefix(line, "- Fixed:"); found && len(entries) > 0 {
			entries[len(entries)-1].Open = strings.TrimSpace(value) == ""
		}
	}
	return entries
}

// openFixKeys is the open keys of the fix document, in document order; an absent document has none.
func openFixKeys(file string) ([]string, error) {
	text, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var keys []string
	for _, e := range ReadFixDocument(string(text)) {
		if e.Open {
			keys = append(keys, e.Key)
		}
	}
	return keys, nil
}

// CheckFixes recomputes, from the stories and the owner's fix document, the open keys the stories submitted with fix still hold.
func CheckFixes(path string) ([]SubmittedWithFix, error) {
	invalid := fmt.Errorf("%w: %q", ErrInvalidFixPath, path)
	info, err := os.Stat(path)
	if path == "" || err != nil {
		return nil, invalid
	}
	var stories []string
	var fixFile string
	switch {
	case info.IsDir() || strings.HasSuffix(path, ".epic.md"):
		epicFile, err := epicOf(path, info.IsDir())
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidFixPath, err)
		}
		fixFile = strings.TrimSuffix(epicFile, ".epic.md") + fixSuffix
		stories = storiesUnder(filepath.Dir(epicFile))
	case strings.HasSuffix(path, storySuffix):
		stories = []string{path}
		fixFile = ownerFixOfStory(path)
	default:
		return nil, invalid
	}
	return submittedWithFix(stories, fixFile)
}

func epicOf(path string, isDir bool) (string, error) {
	if !isDir {
		return path, nil
	}
	found, _ := filepath.Glob(filepath.Join(path, "*.epic.md"))
	if len(found) != 1 {
		return "", fmt.Errorf("%d epics in %s", len(found), path)
	}
	return found[0], nil
}

// ownerFixOfStory is the fix document of the epic one level above the story directory, else of the feature itself.
func ownerFixOfStory(story string) string {
	dir := filepath.Dir(story)
	if found, _ := filepath.Glob(filepath.Join(filepath.Dir(dir), "*.epic.md")); len(found) == 1 {
		return strings.TrimSuffix(found[0], ".epic.md") + fixSuffix
	}
	return filepath.Join(dir, strings.TrimSuffix(filepath.Base(story), storySuffix)+fixSuffix)
}

func storiesUnder(root string) []string {
	var stories []string
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return nil
		case d.IsDir() && (d.Name() == "__done" || d.Name() == "__cancelled" || d.Name() == "__future" || d.Name() == "__chore"):
			return filepath.SkipDir
		case !d.IsDir() && strings.HasSuffix(d.Name(), storySuffix):
			stories = append(stories, p)
		}
		return nil
	})
	return stories
}

func submittedWithFix(stories []string, fixFile string) ([]SubmittedWithFix, error) {
	open, err := openFixKeys(fixFile)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidFixPath, err)
	}
	text, err := os.ReadFile(fixFile)
	known := map[string]bool{}
	if err == nil {
		for _, e := range ReadFixDocument(string(text)) {
			known[e.Key] = true
		}
	}
	isOpen := map[string]bool{}
	for _, k := range open {
		isOpen[k] = true
	}
	sort.Slice(stories, func(i, j int) bool { return storySlug(stories[i]) < storySlug(stories[j]) })
	var found []SubmittedWithFix
	for _, story := range stories {
		keys, err := submittedKeys(story)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidFixPath, err)
		}
		sort.Strings(keys)
		for _, key := range keys {
			if isOpen[key] || !known[key] {
				found = append(found, SubmittedWithFix{Story: storySlug(story), Key: key, NoEntry: !known[key]})
			}
		}
	}
	return found, nil
}

func storySlug(path string) string { return strings.TrimSuffix(filepath.Base(path), storySuffix) }

// submittedKeys is the distinct keys of the Decisions lines of a SUBMITTED or LANDED story.
func submittedKeys(storyPath string) ([]string, error) {
	text, err := os.ReadFile(storyPath)
	if err != nil {
		return nil, err
	}
	if status := storyStatus(string(text)); status != "SUBMITTED" && status != "LANDED" {
		return nil, nil
	}
	var keys []string
	seen := map[string]bool{}
	inDecisions := false
	for _, line := range strings.Split(strings.ReplaceAll(string(text), "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "## ") {
			inDecisions = line == "## Decisions" || line == "## Décisions"
			continue
		}
		if m := submittedFix.FindStringSubmatch(line); inDecisions && m != nil && !seen[m[1]] {
			seen[m[1]] = true
			keys = append(keys, m[1])
		}
	}
	return keys, nil
}

// storyStatus reads the frontmatter key, else the legacy marker of the header zone; empty when unreadable.
func storyStatus(text string) string {
	doc, _, err := frontmatter.Parse(text)
	if err != nil {
		return ""
	}
	if v, ok := doc.Meta.Get("status"); ok {
		return v
	}
	for _, line := range strings.SplitAfter(doc.Body, "\n") {
		if strings.HasPrefix(line, "## ") {
			break
		}
		if meta, _, ok := frontmatter.ReadMarker("story", line); ok {
			if v, found := meta.Get("status"); found {
				return v
			}
		}
	}
	return ""
}
