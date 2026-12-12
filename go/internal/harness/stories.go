// Stories of a run — the target resolution, the story statuses and the sync of the run with features/.
//
// Design: features/agent-iteration/drop-batches/drop-batches.design.md
// Requirements: R-DROPBATCHES-02, R-DROPBATCHES-03, R-DROPBATCHES-05, R-DROPBATCHES-06, R-DROPBATCHES-07
package harness

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/robusta-build/rb-compound/go/internal/frontmatter"
)

type StoryStatus string

const (
	StoryRunning   StoryStatus = "running"
	StorySubmitted StoryStatus = "submitted"
	StoryStopped   StoryStatus = "stopped"
	StorySkipped   StoryStatus = "skipped"
)

// StoryRun is one story of the run; Stop is set when stopped, Cause when skipped.
type StoryRun struct {
	Story     string      `json:"story"`
	DependsOn []string    `json:"dependsOn"`
	Status    StoryStatus `json:"status"`
	Stop      *Stop       `json:"stop,omitempty"`
	Cause     string      `json:"cause,omitempty"`
}

// RunOver is true when the turn may end: finished, a valid run stop, or at least one story and none running.
func RunOver(s State) bool {
	if s.Finished || HasValidStop(s) {
		return true
	}
	for _, r := range s.Stories {
		if r.Status == StoryRunning {
			return false
		}
	}
	return len(s.Stories) > 0
}

// HasValidStop is true when the run stop holds a motive from 1 to 7 and a detail.
func HasValidStop(s State) bool {
	return s.Stop != nil && IsValid(s.Stop.Motive) && strings.TrimSpace(s.Stop.Detail) != ""
}

// Running lists the stories still running, in the order of the run.
func (s State) Running() []string {
	var out []string
	for _, r := range s.Stories {
		if r.Status == StoryRunning {
			out = append(out, r.Story)
		}
	}
	return out
}

type targetKind int

const (
	storyTarget targetKind = iota + 1
	epicTarget
)

var excludedFolders = []string{"__done", "__cancelled", "__future", "__chore"}

func excluded(name string) bool {
	for _, e := range excludedFolders {
		if name == e {
			return true
		}
	}
	return false
}

// storyFile is one story file found under features/.
type storyFile struct {
	slug     string
	path     string
	archived bool
}

// scanStories lists every `<slug>/<slug>.story.md` under dir; the excluded folders are skipped, except __done, __cancelled and __future when withArchived; __chore is always skipped, __done being flagged.
func scanStories(dir string, withArchived bool) []storyFile {
	var found []storyFile
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			skipped := excluded(d.Name()) && (!withArchived || d.Name() == "__chore")
			if p != dir && (skipped || strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		slug, ok := strings.CutSuffix(d.Name(), ".story.md")
		if !ok || filepath.Base(filepath.Dir(p)) != slug {
			return nil
		}
		found = append(found, storyFile{slug: slug, path: p, archived: underFolder(dir, p, "__done")})
		return nil
	})
	sort.Slice(found, func(i, j int) bool { return found[i].path < found[j].path })
	return found
}

func underFolder(top, path, folder string) bool {
	rel, err := filepath.Rel(top, path)
	if err != nil {
		return false
	}
	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		if part == folder {
			return true
		}
	}
	return false
}

func featuresDir(root string) string { return filepath.Join(root, "features") }

// resolveTarget reads the slug as a story, an epic, or both; neither is a *FieldError.
func resolveTarget(root, slug string) (kind targetKind, epicDir string, err error) {
	isStory := false
	for _, f := range scanStories(featuresDir(root), false) {
		if f.slug == slug {
			isStory = true
		}
	}
	epicDirs := epicFolders(root, slug)
	switch {
	case isStory && len(epicDirs) > 0:
		return 0, "", &FieldError{"target", slug + " is a story and an epic"}
	case isStory:
		return storyTarget, "", nil
	case len(epicDirs) > 0:
		return epicTarget, epicDirs[0], nil
	}
	return 0, "", &FieldError{"target", "no story or epic " + slug}
}

// epicFolders lists the directories features/**/<slug>/ holding an `*.epic.md`, the excluded folders aside.
func epicFolders(root, slug string) []string {
	var found []string
	top := featuresDir(root)
	_ = filepath.WalkDir(top, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		if p != top && (excluded(d.Name()) || strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if d.Name() != slug {
			return nil
		}
		if matches, _ := filepath.Glob(filepath.Join(p, "*.epic.md")); len(matches) > 0 {
			found = append(found, p)
		}
		return nil
	})
	return found
}

// storyFacts is what the file of a story says: its status word and its dependsOn.
type storyFacts struct {
	status    string
	dependsOn []string
}

func readFacts(path string) storyFacts {
	data, err := os.ReadFile(path)
	if err != nil {
		return storyFacts{}
	}
	text := string(data)
	var facts storyFacts
	doc, _, perr := frontmatter.Parse(text)
	if perr == nil {
		if v, ok := doc.Meta.Get("status"); ok {
			facts.status = firstWord(v)
		}
		if v, ok := doc.Meta.Get("dependsOn"); ok {
			facts.dependsOn = splitList(v)
		}
		text = doc.Body
	}
	if facts.status == "" {
		facts.status = legacyStatus(text)
	}
	return facts
}

func legacyStatus(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if meta, _, ok := frontmatter.ReadMarker("story", line); ok {
			if v, found := meta.Get("status"); found {
				return firstWord(v)
			}
		}
	}
	return ""
}

func firstWord(s string) string {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return ""
	}
	return strings.ToUpper(fields[0])
}

func splitList(v string) []string {
	var out []string
	for _, item := range strings.Split(v, ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}

func deliveredStatus(status string) bool {
	return status == "SUBMITTED" || status == "LANDED" || status == "DONE"
}

func startable(status string) bool { return status == "ACTIVE" || status == "READY" }

// storyIndex resolves slugs against features/, __done and __future included.
type storyIndex struct{ byslug map[string][]storyFile }

func indexStories(root string) storyIndex {
	idx := storyIndex{byslug: map[string][]storyFile{}}
	for _, f := range scanStories(featuresDir(root), true) {
		idx.byslug[f.slug] = append(idx.byslug[f.slug], f)
	}
	return idx
}

// find is the story file of slug: the single one outside __done, else one under __done; ambiguous when several outside, absent when none.
func (idx storyIndex) find(slug string) (file storyFile, ambiguous, found bool) {
	var outside, inside []storyFile
	for _, f := range idx.byslug[slug] {
		if f.archived {
			inside = append(inside, f)
		} else {
			outside = append(outside, f)
		}
	}
	switch {
	case len(outside) > 1:
		return storyFile{}, true, false
	case len(outside) == 1:
		return outside[0], false, true
	case len(inside) > 0:
		return inside[0], false, true
	}
	return storyFile{}, false, false
}

func (idx storyIndex) delivered(slug string) bool {
	f, _, ok := idx.find(slug)
	return ok && (f.archived || deliveredStatus(readFacts(f.path).status))
}

// listRunStories is the first listing of a target: the story itself, or every ACTIVE or READY story of the epic.
func listRunStories(root, target string, kind targetKind, epicDir string) []storyFile {
	if kind == storyTarget {
		for _, f := range scanStories(featuresDir(root), false) {
			if f.slug == target {
				return []storyFile{f}
			}
		}
		return nil
	}
	var out []storyFile
	for _, f := range scanStories(epicDir, false) {
		if startable(readFacts(f.path).status) {
			out = append(out, f)
		}
	}
	return out
}

// syncStories brings the stories of the run in line with the files; it never touches the run stop.
func syncStories(root string, st *State) {
	idx := indexStories(root)
	known := map[string]int{}
	for i, r := range st.Stories {
		known[r.Story] = i
	}
	if kind, epicDir, err := resolveTarget(root, st.Target); err == nil {
		for _, f := range listRunStories(root, st.Target, kind, epicDir) {
			if _, ok := known[f.slug]; !ok {
				known[f.slug] = len(st.Stories)
				st.Stories = append(st.Stories, StoryRun{Story: f.slug, DependsOn: []string{}, Status: StoryRunning})
			}
		}
	}
	for i := range st.Stories {
		r := &st.Stories[i]
		file, _, found := idx.find(r.Story)
		if !found {
			continue
		}
		facts := readFacts(file.path)
		r.DependsOn = facts.dependsOn
		if r.DependsOn == nil {
			r.DependsOn = []string{}
		}
		if r.Status != StoryStopped && (file.archived || deliveredStatus(facts.status)) {
			r.Status, r.Cause, r.Stop = StorySubmitted, "", nil
		}
	}
	stopUnknownDependencies(st, idx)
	stopCycles(st)
	skipDependants(st, idx)
}

func (st *State) storyIndex() map[string]*StoryRun {
	out := map[string]*StoryRun{}
	for i := range st.Stories {
		out[st.Stories[i].Story] = &st.Stories[i]
	}
	return out
}

func (r *StoryRun) open() bool { return r.Status == StoryRunning || r.Status == StorySkipped }

func (r *StoryRun) stopWith(motive StopMotive, detail string) {
	r.Status, r.Cause, r.Stop = StoryStopped, "", &Stop{Motive: motive, Detail: detail}
}

func stopUnknownDependencies(st *State, idx storyIndex) {
	for i := range st.Stories {
		r := &st.Stories[i]
		if !r.open() {
			continue
		}
		for _, dep := range r.DependsOn {
			if _, ambiguous, found := idx.find(dep); !found || ambiguous {
				r.stopWith(BrokenPlan, "dependsOn unknown: "+dep)
				break
			}
		}
	}
}

// stopCycles stops each open story that can reach itself through the dependsOn of the stories of the run.
func stopCycles(st *State) {
	byName := st.storyIndex()
	var onCycle []*StoryRun
	for i := range st.Stories {
		r := &st.Stories[i]
		if r.open() && reaches(byName, r.Story, r.Story) {
			onCycle = append(onCycle, r)
		}
	}
	details := map[*StoryRun]string{}
	for _, r := range onCycle {
		var cycle []string
		for _, other := range onCycle {
			if reaches(byName, r.Story, other.Story) && reaches(byName, other.Story, r.Story) {
				cycle = append(cycle, other.Story)
			}
		}
		details[r] = "dependsOn cycle: " + strings.Join(cycle, ", ")
	}
	for r, detail := range details {
		r.stopWith(BrokenPlan, detail)
	}
}

// reaches is true when to is reachable from from by one or more dependsOn edges among the open stories of the run.
func reaches(byName map[string]*StoryRun, from, to string) bool {
	seen := map[string]bool{}
	queue := []string{from}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		r := byName[cur]
		if r == nil || !r.open() {
			continue
		}
		for _, dep := range r.DependsOn {
			if dep == to {
				return true
			}
			if !seen[dep] {
				seen[dep] = true
				queue = append(queue, dep)
			}
		}
	}
	return false
}

// skipDependants recomputes skipped from scratch: a dependency stopped or skipped, or neither delivered nor in the run.
func skipDependants(st *State, idx storyIndex) {
	byName := st.storyIndex()
	for i := range st.Stories {
		if r := &st.Stories[i]; r.Status == StorySkipped {
			r.Status, r.Cause = StoryRunning, ""
		}
	}
	for changed := true; changed; {
		changed = false
		for i := range st.Stories {
			r := &st.Stories[i]
			if r.Status != StoryRunning {
				continue
			}
			if cause := skipCause(r, byName, idx); cause != "" {
				r.Status, r.Cause, changed = StorySkipped, cause, true
			}
		}
	}
}

func skipCause(r *StoryRun, byName map[string]*StoryRun, idx storyIndex) string {
	for _, dep := range r.DependsOn {
		other, inRun := byName[dep]
		switch {
		case !inRun:
			if !idx.delivered(dep) {
				return dep
			}
		case other.Status == StoryStopped:
			return dep
		case other.Status == StorySkipped:
			return other.Cause
		}
	}
	return ""
}

// stopStory records a story stop on a synced state; a *FieldError leaves the state unchanged.
func stopStory(root string, st *State, story string, stop Stop) error {
	syncStories(root, st)
	var target *StoryRun
	for i := range st.Stories {
		if st.Stories[i].Story == story {
			target = &st.Stories[i]
		}
	}
	switch {
	case target == nil:
		return &FieldError{"stop.story", fmt.Sprintf("not a story of the run: %s", story)}
	case stop.Motive != BrokenPlan && stop.Motive != EscalationBudgetExhausted:
		return &FieldError{"stop.motive", "a story stop is motive 4 or 7"}
	case strings.TrimSpace(stop.Detail) == "":
		return &FieldError{"stop.detail", "must not be empty"}
	}
	target.stopWith(stop.Motive, stop.Detail)
	skipDependants(st, indexStories(root))
	return nil
}
