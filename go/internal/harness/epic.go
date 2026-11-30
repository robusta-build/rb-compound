package harness

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/robusta-build/rb-compound/go/internal/frontmatter"
)

var (
	ErrNoEpic       = errors.New("no epic for the branch")
	ErrSeveralEpics = errors.New("several epics for the branch")
	ErrNotEpic      = errors.New("not an epic")
	ErrNoBase       = errors.New("no base")
)

// resolveEpic is the epic file and its path from the repository root: dir-relative epic when given, else the single epic of the branch epic/<name>.
func resolveEpic(dir, epic, top string) (file, display string, err error) {
	if epic != "" {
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
	branch, err := runGit(dir, "symbolic-ref", "--short", "HEAD")
	name, onEpic := strings.CutPrefix(branch, "epic/")
	if err != nil || !onEpic || name == "" {
		return "", "", fmt.Errorf("%w: HEAD is not on a branch epic/<name>", ErrNoEpic)
	}
	candidates := epicsNamed(top, name)
	switch len(candidates) {
	case 0:
		return "", "", fmt.Errorf("%w: epic/%s", ErrNoEpic, name)
	case 1:
		return candidates[0], relativeTo(top, candidates[0]), nil
	}
	for i := range candidates {
		candidates[i] = relativeTo(top, candidates[i])
	}
	return "", "", fmt.Errorf("%w: %s", ErrSeveralEpics, strings.Join(candidates, ", "))
}

func relativeTo(top, file string) string {
	realTop, _ := filepath.EvalSymlinks(top)
	realFile, _ := filepath.EvalSymlinks(file)
	if rel, err := filepath.Rel(realTop, realFile); err == nil && !strings.HasPrefix(rel, "..") {
		return filepath.ToSlash(rel)
	}
	return file
}

// epicsNamed lists the `*.epic.md` of features/ outside `__done` whose `epic` key, or else file name, is name.
func epicsNamed(top, name string) []string {
	var found []string
	_ = filepath.WalkDir(filepath.Join(top, "features"), func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return nil
		case d.IsDir() && d.Name() == "__done":
			return filepath.SkipDir
		case d.IsDir() || !strings.HasSuffix(d.Name(), ".epic.md"):
			return nil
		}
		content, readErr := os.ReadFile(p)
		if readErr != nil {
			return nil
		}
		if doc, _, parseErr := frontmatter.Parse(string(content)); parseErr == nil {
			if key, present := doc.Meta.Get("epic"); present {
				if key == name {
					found = append(found, p)
				}
				return nil
			}
		}
		if d.Name() == name+".epic.md" {
			found = append(found, p)
		}
		return nil
	})
	return found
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
