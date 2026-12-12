package harness

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// DirtyPath is a tracked path that differs from HEAD and the owner it belongs to.
type DirtyPath struct {
	Class string // "target", "epic:<slug>", "story:<slug>" or "other"
	Path  string // relative to the worktree root, `/` separators
}

// CleanState is the outcome of ClassifyClean: the unsafe reasons, or the classified dirty paths.
type CleanState struct {
	Unsafe []string
	Paths  []DirtyPath
}

// ClassifyClean labels each dirty tracked path with its Compound owner, or reports the git states that forbid a commit. Writes nothing.
func ClassifyClean(dir string, targets ...string) (CleanState, error) {
	top, err := runGit(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return CleanState{}, fmt.Errorf("%w: %s", ErrNotRepository, dir)
	}
	tolerated, err := toleranceOf(dir, top, targets)
	if err != nil {
		return CleanState{}, err
	}
	if unsafe := unsafeReasons(top); len(unsafe) > 0 {
		return CleanState{Unsafe: unsafe}, nil
	}
	out, err := rawGit(top, "--no-optional-locks", "status", "--porcelain=v1", "-z", "--no-renames", "--untracked-files=no")
	if err != nil {
		return CleanState{}, fmt.Errorf("git status: %w", err)
	}
	classes := map[string]string{}
	for _, entry := range strings.Split(out, "\x00") {
		if len(entry) <= 3 {
			continue
		}
		path := entry[3:]
		switch {
		case isUnmerged(entry[:2]):
			classes[path] = "other"
		case tolerated(path):
			classes[path] = "target"
		default:
			classes[path] = ownerOf(top, path)
		}
	}
	paths := make([]string, 0, len(classes))
	for path := range classes {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	state := CleanState{}
	for _, path := range paths {
		state.Paths = append(state.Paths, DirtyPath{Class: classes[path], Path: path})
	}
	return state, nil
}

var unsafeMarkers = []struct{ reason, marker string }{
	{"merge in progress", "MERGE_HEAD"},
	{"rebase in progress", "rebase-merge"},
	{"rebase in progress", "rebase-apply"},
	{"cherry-pick in progress", "CHERRY_PICK_HEAD"},
	{"revert in progress", "REVERT_HEAD"},
}

func unsafeReasons(top string) []string {
	var reasons []string
	if _, err := runGit(top, "symbolic-ref", "-q", "HEAD"); err != nil {
		reasons = append(reasons, "detached HEAD")
	}
	return append(reasons, operationsInProgress(top)...)
}

// InProgress is the reasons of the merge, rebase, cherry-pick or revert in progress, in marker order; never "detached HEAD". Writes nothing.
func InProgress(dir string) ([]string, error) {
	top, err := runGit(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrNotRepository, dir)
	}
	return operationsInProgress(top), nil
}

func operationsInProgress(top string) []string {
	var reasons []string
	for _, m := range unsafeMarkers {
		if gitPathExists(top, m.marker) && (len(reasons) == 0 || reasons[len(reasons)-1] != m.reason) {
			reasons = append(reasons, m.reason)
		}
	}
	return reasons
}

func gitPathExists(top, marker string) bool {
	path, err := runGit(top, "rev-parse", "--git-path", marker)
	if err != nil {
		return false
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(top, path)
	}
	_, err = os.Stat(path)
	return err == nil
}

// ownerOf applies rules 3 to 5 of the classes: the epic above a Compound document, else its story, else other.
func ownerOf(top, path string) string {
	if !hasCompoundSuffix(path) {
		return "other"
	}
	folder := path[:strings.LastIndex(path, "/")+1]
	for current := folder; ; current = parentFolder(current) {
		if stems := globStems(top, current, ".epic.md"); len(stems) > 0 {
			return "epic:" + stems[0]
		}
		if current == "" {
			break
		}
	}
	if stems := globStems(top, folder, ".story.md"); len(stems) > 0 {
		return "story:" + stems[0]
	}
	return "other"
}

func hasCompoundSuffix(path string) bool {
	for _, suffix := range compoundSuffixes {
		if strings.HasSuffix(path, suffix) {
			return true
		}
	}
	return false
}

func globStems(top, folder, suffix string) []string {
	matches, _ := filepath.Glob(filepath.Join(top, filepath.FromSlash(folder), "*"+suffix))
	var stems []string
	for _, m := range matches {
		stems = append(stems, strings.TrimSuffix(filepath.Base(m), suffix))
	}
	sort.Strings(stems)
	return stems
}
