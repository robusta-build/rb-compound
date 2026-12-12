package harness

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var (
	ErrNoEpic  = errors.New("no epic given: pass --epic")
	ErrNotEpic = errors.New("not an epic")
	ErrNoBase  = errors.New("no base")
)

// resolveEpic is the epic file and its path from the repository root: the dir-relative epic given; no epic is ErrNoEpic, the branch is never read.
func resolveEpic(dir, epic, top string) (file, display string, err error) {
	if epic == "" {
		return "", "", ErrNoEpic
	}
	file = epic
	if !filepath.IsAbs(file) {
		file = filepath.Join(dir, file)
	}
	info, statErr := os.Stat(file)
	if statErr != nil || info.IsDir() || !strings.HasSuffix(file, ".epic.md") {
		return "", "", fmt.Errorf("%w: %s", ErrNotEpic, epic)
	}
	return file, relativeTo(top, file), nil
}

func relativeTo(top, file string) string {
	realTop, _ := filepath.EvalSymlinks(top)
	realFile, _ := filepath.EvalSymlinks(file)
	if rel, err := filepath.Rel(realTop, realFile); err == nil && !strings.HasPrefix(rel, "..") {
		return filepath.ToSlash(rel)
	}
	return file
}

// mergeBase is the merge-base of HEAD with ref, or with develop, else main, when ref is empty.
func mergeBase(top, ref string) (string, error) {
	if ref == "" {
		for _, candidate := range []string{"develop", "main"} {
			if _, err := runGit(top, "rev-parse", "--verify", "--quiet", candidate+"^{commit}"); err == nil {
				ref = candidate
				break
			}
		}
		if ref == "" {
			return "", fmt.Errorf("%w: neither develop nor main", ErrNoBase)
		}
	}
	base, err := runGit(top, "merge-base", "HEAD", ref)
	if err != nil || base == "" {
		return "", fmt.Errorf("%w: %s", ErrNoBase, ref)
	}
	return base, nil
}

func gitList(top string, args ...string) ([]string, error) {
	out, err := rawGit(top, args...)
	if err != nil {
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	var names []string
	for _, name := range strings.Split(out, "\x00") {
		if name != "" {
			names = append(names, name)
		}
	}
	return names, nil
}

func uniqueSorted(names []string) []string {
	sort.Strings(names)
	var out []string
	for i, name := range names {
		if i == 0 || name != names[i-1] {
			out = append(out, name)
		}
	}
	return out
}
