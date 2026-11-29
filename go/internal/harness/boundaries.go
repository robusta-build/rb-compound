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

type BoundaryReason string

const (
	NoMode           BoundaryReason = "has no mode"
	UnknownMode      BoundaryReason = "has an unknown mode"
	ConflictingModes BoundaryReason = "has conflicting modes"
	NoPath           BoundaryReason = "has no path"
	InvalidPath      BoundaryReason = "has an invalid path"
	NoBoundary       BoundaryReason = "has no boundary"
	ReadOnlyTouched  BoundaryReason = "read-only touched"
)

type BoundaryFailure struct {
	Subject string // boundary title, cleaned path or epic path
	Reason  BoundaryReason
	Value   string   // the mode or path, for the reasons that carry one
	Files   []string // for ReadOnlyTouched, sorted
}

type BoundariesInput struct {
	Dir  string // any directory of the worktree
	Epic string // epic file path; empty: the epic of the branch
	Base string // ref; empty: develop, else main
}

var (
	ErrNoEpic       = errors.New("no epic for the branch")
	ErrSeveralEpics = errors.New("several epics for the branch")
	ErrNotEpic      = errors.New("not an epic")
	ErrNoBase       = errors.New("no base")
)

// Line renders one failure line of the CLI.
func (f BoundaryFailure) Line() string {
	line := f.Subject + " " + string(f.Reason)
	switch {
	case len(f.Files) > 0:
		line += ": " + strings.Join(f.Files, ", ")
	case f.Value != "":
		line += ": " + f.Value
	}
	return line
}

// CheckBoundaries returns the failed facts of the diff against the epic; empty means pass.
func CheckBoundaries(in BoundariesInput) ([]BoundaryFailure, error) {
	top, err := runGit(in.Dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrNotRepository, in.Dir)
	}
	epicFile, epicName, err := resolveEpic(in, top)
	if err != nil {
		return nil, err
	}
	text, err := os.ReadFile(epicFile)
	if err != nil {
		return nil, err
	}
	blocks := ReadEpicBoundaries(string(text))
	failures := dataFacts(blocks, epicName)
	if len(failures) == 0 {
		base, err := mergeBase(top, in.Base)
		if err != nil {
			return nil, err
		}
		if failures, err = diffFacts(top, base, blocks); err != nil {
			return nil, err
		}
	}
	sortFailures(failures)
	return failures, nil
}

func resolveEpic(in BoundariesInput, top string) (file, display string, err error) {
	if in.Epic != "" {
		file = in.Epic
		if !filepath.IsAbs(file) {
			file = filepath.Join(in.Dir, file)
		}
		info, statErr := os.Stat(file)
		if statErr != nil || info.IsDir() || !strings.HasSuffix(file, ".epic.md") {
			return "", "", fmt.Errorf("%w: %s", ErrNotEpic, in.Epic)
		}
		return file, relativeTo(top, file), nil
	}
	branch, err := runGit(in.Dir, "symbolic-ref", "--short", "HEAD")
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

// effectiveMode is the one valid mode of a block, false when it has none or several.
func effectiveMode(b EpicBoundary) (BoundaryMode, bool) {
	var found BoundaryMode
	for _, value := range b.Modes {
		mode := BoundaryMode(value)
		if mode != ReadOnly && mode != ModifiableByThisEpic {
			return "", false
		}
		if found != "" && found != mode {
			return "", false
		}
		found = mode
	}
	return found, found != ""
}

func dataFacts(blocks []EpicBoundary, epicName string) []BoundaryFailure {
	var failures []BoundaryFailure
	fail := func(subject string, reason BoundaryReason, value string) {
		failures = append(failures, BoundaryFailure{Subject: subject, Reason: reason, Value: value})
	}
	if len(blocks) == 0 {
		fail(epicName, NoBoundary, "")
	}
	pathModes := map[string]map[BoundaryMode]bool{}
	for _, b := range blocks {
		mode, ok := blockModeFacts(b, fail)
		switch cleaned, valid := cleanBoundaryPath(b.Path); {
		case b.Path == "":
			fail(b.Title, NoPath, "")
		case !valid:
			fail(b.Title, InvalidPath, b.Path)
		case ok:
			addMode(pathModes, cleaned, mode)
		}
	}
	for subject, modes := range pathModes {
		if len(modes) > 1 {
			fail(subject, ConflictingModes, "")
		}
	}
	return failures
}

func blockModeFacts(b EpicBoundary, fail func(string, BoundaryReason, string)) (BoundaryMode, bool) {
	if len(b.Modes) == 0 {
		fail(b.Title, NoMode, "")
		return "", false
	}
	seen := map[string]bool{}
	valid := map[BoundaryMode]bool{}
	for _, value := range b.Modes {
		mode := BoundaryMode(value)
		switch {
		case mode == ReadOnly || mode == ModifiableByThisEpic:
			valid[mode] = true
		case !seen[value]:
			fail(b.Title, UnknownMode, value)
		}
		seen[value] = true
	}
	switch {
	case len(valid) > 1:
		fail(b.Title, ConflictingModes, "")
	case len(seen) == len(valid) && len(valid) == 1:
		return effectiveMode(b)
	}
	return "", false
}

func addMode(group map[string]map[BoundaryMode]bool, key string, mode BoundaryMode) {
	if group[key] == nil {
		group[key] = map[BoundaryMode]bool{}
	}
	group[key][mode] = true
}

func sortFailures(failures []BoundaryFailure) {
	sort.SliceStable(failures, func(i, j int) bool {
		a, b := failures[i], failures[j]
		if a.Subject != b.Subject {
			return a.Subject < b.Subject
		}
		if a.Reason != b.Reason {
			return a.Reason < b.Reason
		}
		return a.Value < b.Value
	})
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

func diffFacts(top, base string, blocks []EpicBoundary) ([]BoundaryFailure, error) {
	touched, err := gitList(top, "diff", "--name-only", "--no-renames", "-z", base)
	if err != nil {
		return nil, err
	}
	untracked, err := gitList(top, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	return coverageFailures(uniqueSorted(append(touched, untracked...)), blocks), nil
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

func within(folder, file string) bool { return file == folder || strings.HasPrefix(file, folder+"/") }

type pathBoundary struct {
	path string
	mode BoundaryMode
}

func coverageFailures(touched []string, blocks []EpicBoundary) []BoundaryFailure {
	var zones []pathBoundary
	for _, b := range blocks {
		mode, _ := effectiveMode(b)
		cleaned, _ := cleanBoundaryPath(b.Path)
		zones = append(zones, pathBoundary{cleaned, mode})
	}
	grouped := map[string][]string{}
	for _, file := range touched {
		if zone, covered := longestZone(zones, file); covered && zone.mode == ReadOnly {
			grouped[zone.path] = append(grouped[zone.path], file)
		}
	}
	var failures []BoundaryFailure
	for subject, files := range grouped {
		failures = append(failures, BoundaryFailure{Subject: subject, Reason: ReadOnlyTouched, Files: files})
	}
	return failures
}

func longestZone(zones []pathBoundary, file string) (pathBoundary, bool) {
	best := -1
	var chosen pathBoundary
	for _, z := range zones {
		if within(z.path, file) && len(z.path) > best {
			best, chosen = len(z.path), z
		}
	}
	return chosen, best >= 0
}
