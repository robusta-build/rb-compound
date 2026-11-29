package harness

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/robusta-build/rb-compound/go/internal/frontmatter"
	"go.yaml.in/yaml/v3"
)

type BoundaryReason string

const (
	NoMode            BoundaryReason = "has no mode"
	UnknownMode       BoundaryReason = "has an unknown mode"
	ConflictingModes  BoundaryReason = "has conflicting modes"
	NoPath            BoundaryReason = "has no path"
	InvalidPath       BoundaryReason = "has an invalid path"
	UnknownModule     BoundaryReason = "unknown in roadmap.yaml"
	NoBoundary        BoundaryReason = "has no boundary"
	RoadmapMissing    BoundaryReason = "missing"
	RoadmapUnreadable BoundaryReason = "unreadable"
	NewModule         BoundaryReason = "is a new module absent from roadmap.yaml"
	ReadOnlyTouched   BoundaryReason = "read-only touched"
	UndeclaredTouched BoundaryReason = "touched, declared by no boundary"
)

const roadmapFile = "roadmap.yaml"

type BoundaryFailure struct {
	Subject string // boundary title, module id, path, folder, epic path or "roadmap.yaml"
	Reason  BoundaryReason
	Value   string   // the mode, path or YAML error, for the reasons that carry one
	Files   []string // for touched reasons, sorted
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

type roadmapModule struct{ id, path string }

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
	modules, roadmapFailure := readRoadmap(filepath.Join(top, roadmapFile))
	failures := dataFacts(ReadEpicBoundaries(string(text)), epicName, modules, roadmapFailure)
	if len(failures) == 0 {
		base, err := mergeBase(top, in.Base)
		if err != nil {
			return nil, err
		}
		if failures, err = diffFacts(top, base, ReadEpicBoundaries(string(text)), modules); err != nil {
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

func readRoadmap(file string) ([]roadmapModule, *BoundaryFailure) {
	data, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return nil, &BoundaryFailure{Subject: roadmapFile, Reason: RoadmapMissing}
	}
	if err == nil {
		var modules []roadmapModule
		if modules, err = parseRoadmap(data); err == nil {
			return modules, nil
		}
	}
	return nil, &BoundaryFailure{Subject: roadmapFile, Reason: RoadmapUnreadable, Value: strings.Join(strings.Fields(err.Error()), " ")}
}

func parseRoadmap(data []byte) ([]roadmapModule, error) {
	var doc struct {
		Modules *[]struct {
			ID   string `yaml:"id"`
			Path string `yaml:"path"`
		} `yaml:"modules"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if doc.Modules == nil {
		return nil, errors.New("no modules key")
	}
	var modules []roadmapModule
	for _, m := range *doc.Modules {
		p := path.Clean(strings.ReplaceAll(m.Path, "\\", "/"))
		if m.ID != "" && m.Path != "" && p != "." {
			modules = append(modules, roadmapModule{id: m.ID, path: p})
		}
	}
	return modules, nil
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

func dataFacts(blocks []EpicBoundary, epicName string, modules []roadmapModule, roadmapFailure *BoundaryFailure) []BoundaryFailure {
	var failures []BoundaryFailure
	fail := func(subject string, reason BoundaryReason, value string) {
		failures = append(failures, BoundaryFailure{Subject: subject, Reason: reason, Value: value})
	}
	if len(blocks) == 0 {
		fail(epicName, NoBoundary, "")
	}
	moduleModes := map[string]map[BoundaryMode]bool{}
	pathModes := map[string]map[BoundaryMode]bool{}
	known := map[string]bool{}
	for _, m := range modules {
		known[m.id] = true
	}
	for _, b := range blocks {
		mode, ok := blockModeFacts(b, fail)
		if b.moduleZoom() {
			if roadmapFailure == nil && !known[b.Name] {
				fail(b.Name, UnknownModule, "")
			}
			if ok {
				addMode(moduleModes, b.Name, mode)
			}
			continue
		}
		switch cleaned, valid := cleanBoundaryPath(b.Path); {
		case b.Path == "":
			fail(b.Title, NoPath, "")
		case !valid:
			fail(b.Title, InvalidPath, b.Path)
		case ok:
			addMode(pathModes, cleaned, mode)
		}
	}
	for _, group := range []map[string]map[BoundaryMode]bool{moduleModes, pathModes} {
		for subject, modes := range group {
			if len(modes) > 1 {
				fail(subject, ConflictingModes, "")
			}
		}
	}
	if roadmapFailure != nil {
		failures = append(failures, *roadmapFailure)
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

func diffFacts(top, base string, blocks []EpicBoundary, modules []roadmapModule) ([]BoundaryFailure, error) {
	touched, err := gitList(top, "diff", "--name-only", "--no-renames", "-z", base)
	if err != nil {
		return nil, err
	}
	added, err := gitList(top, "diff", "--name-only", "--no-renames", "--diff-filter=A", "-z", base)
	if err != nil {
		return nil, err
	}
	untracked, err := gitList(top, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	touched = uniqueSorted(append(touched, untracked...))
	added = uniqueSorted(append(added, untracked...))
	if old, err := rawGit(top, "show", base+":"+roadmapFile); err == nil {
		if oldModules, err := parseRoadmap([]byte(old)); err == nil {
			modules = append(modules, oldModules...)
		}
	}
	return coverageFailures(touched, blocks, modules, added), nil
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

// ownerOf is the module id of the longest module path containing file.
func ownerOf(modules []roadmapModule, file string) (string, bool) {
	best, id := -1, ""
	for _, m := range modules {
		if within(m.path, file) && len(m.path) > best {
			best, id = len(m.path), m.id
		}
	}
	return id, best >= 0
}

type pathBoundary struct {
	path  string
	mode  BoundaryMode
	owner string
}

func coverageFailures(touched []string, blocks []EpicBoundary, modules []roadmapModule, added []string) []BoundaryFailure {
	moduleMode := map[string]BoundaryMode{}
	var pathZone []pathBoundary
	for _, b := range blocks {
		mode, _ := effectiveMode(b)
		if b.moduleZoom() {
			moduleMode[b.Name] = mode
			continue
		}
		cleaned, _ := cleanBoundaryPath(b.Path)
		owner, _ := ownerOf(modules, cleaned)
		pathZone = append(pathZone, pathBoundary{cleaned, mode, owner})
	}
	type group struct {
		subject string
		reason  BoundaryReason
	}
	grouped := map[group][]string{}
	for _, file := range touched {
		id, inModule := ownerOf(modules, file)
		if !inModule {
			continue
		}
		subject, mode, covered := coverOf(file, id, moduleMode, pathZone)
		switch {
		case !covered:
			grouped[group{id, UndeclaredTouched}] = append(grouped[group{id, UndeclaredTouched}], file)
		case mode == ReadOnly:
			grouped[group{subject, ReadOnlyTouched}] = append(grouped[group{subject, ReadOnlyTouched}], file)
		}
	}
	var failures []BoundaryFailure
	for g, files := range grouped {
		failures = append(failures, BoundaryFailure{Subject: g.subject, Reason: g.reason, Files: files})
	}
	return append(failures, newModuleFailures(added, modules)...)
}

// coverOf is the boundary covering file: the longest path-zoom path of its module, else the module block.
func coverOf(file, module string, moduleMode map[string]BoundaryMode, pathZone []pathBoundary) (string, BoundaryMode, bool) {
	inZoom := false
	best := -1
	var chosen pathBoundary
	for _, p := range pathZone {
		if p.owner != module {
			continue
		}
		inZoom = true
		if within(p.path, file) && len(p.path) > best {
			best, chosen = len(p.path), p
		}
	}
	if inZoom {
		return chosen.path, chosen.mode, best >= 0
	}
	mode, declared := moduleMode[module]
	return module, mode, declared
}

var manifestNames = map[string]bool{
	"Cargo.toml": true, "package.json": true, "pom.xml": true, "build.gradle": true, "build.gradle.kts": true,
	"go.mod": true, "pyproject.toml": true, "compose.yml": true, "compose.yaml": true,
	"docker-compose.yml": true, "docker-compose.yaml": true, "ansible.cfg": true,
}

func newModuleFailures(added []string, modules []roadmapModule) []BoundaryFailure {
	var failures []BoundaryFailure
	seen := map[string]bool{}
	for _, file := range added {
		name := path.Base(file)
		folder := path.Dir(file)
		if !(manifestNames[name] || strings.HasSuffix(name, ".tf")) || folder == "." || seen[folder] {
			continue
		}
		if _, owned := ownerOf(modules, folder); !owned {
			seen[folder] = true
			failures = append(failures, BoundaryFailure{Subject: folder, Reason: NewModule})
		}
	}
	return failures
}
