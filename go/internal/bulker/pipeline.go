package bulker

import (
	"os"
	"strings"
)

type runner struct {
	env      targetEnv
	today    string
	dryRun   bool
	ifExists bool
}

type loaded struct {
	sources    []*sourceDoc
	unparsable []ParseError
	warnings   []string
}

func newReport(phase Phase, target string) Report {
	return Report{
		Version: 2, Phase: phase, Target: target,
		Bulk:    BulkOutcome{Action: "none"},
		Applied: []EntryRef{}, Pending: []EntryRef{}, Skipped: []SkippedEntry{}, Refused: []RefusedEntry{},
		Unparsable: []ParseError{}, Warnings: []string{}, FollowUps: []string{},
	}
}

// relativiser gives a source path as the bulk records it: relative to the bulk, forward slashes on every platform.
func (r runner) relativiser(dir string) func(string) string {
	return func(path string) string { return strings.ReplaceAll(r.env.relative(dir, path), `\`, "/") }
}

func (r runner) refreshOptions(t target) refreshOptions {
	return refreshOptions{bulkPath: t.bulkPath, slug: t.slug, today: r.today, relativise: r.relativiser(t.dir)}
}

func (r runner) loadSources(t target) loaded {
	l := loaded{}
	for _, path := range r.scanSources(t.dir) {
		data, err := os.ReadFile(path)
		if err != nil {
			l.unparsable = append(l.unparsable, ParseError{path, 1, "cannot read the file: " + err.Error()})
			continue
		}
		doc, perr := parseDocument(string(data), path)
		if perr != nil {
			l.unparsable = append(l.unparsable, *perr)
			continue
		}
		l.sources = append(l.sources, doc)
		l.warnings = append(l.warnings, doc.warnings...)
	}
	return l
}

func (r runner) loadBulk(t target) (*bulkFile, *ParseError) {
	if !r.env.exists(t.bulkPath) {
		return nil, nil
	}
	data, err := os.ReadFile(t.bulkPath)
	if err != nil {
		return nil, &ParseError{t.bulkPath, 1, "cannot read the file: " + err.Error()}
	}
	return parseBulk(string(data), t.bulkPath)
}

func (r runner) write(edits []fileEdit, report Report) Report {
	if r.dryRun || len(edits) == 0 {
		return report
	}
	failure := applyEdits(edits)
	if failure == nil {
		return report
	}
	report.ExitCode = 4
	report.Warnings = append(report.Warnings, "write failed on "+failure.path+": "+failure.message)
	if len(failure.written) > 0 {
		report.Warnings = append(report.Warnings, "already replaced: "+strings.Join(failure.written, ", "))
	}
	return report
}

func refusalReport(phase Phase, input string, ref *refusal) Report {
	report := newReport(phase, input)
	report.ExitCode = 1
	if ref.kind == "outside" {
		report.ExitCode = 2
	}
	report.Warnings = []string{ref.message}
	return report
}

func gatheringWarnings(plan refreshPlan) []string {
	var out []string
	// Named once, so it can be keyed by hand before `resolve` needs it.
	for _, ref := range plan.keyless {
		out = append(out, "keyless entry carried on its legacy identity: `"+ref.Head+"` in "+ref.Source+" — key it before `bulker resolve`")
	}
	return append(out, plan.duplicates...)
}

func answeredInSource(plan refreshPlan) []SkippedEntry {
	var out []SkippedEntry
	for _, ref := range plan.answeredInSource {
		out = append(out, SkippedEntry{ref, "answered-in-source"})
	}
	return out
}

// gather rebuilds the bulk from the sources, the only file written.
func (r runner) gather(phase Phase, t target, l loaded, existing *bulkFile, notes []string) Report {
	plan := planRefresh(l.sources, existing, r.refreshOptions(t))
	report := newReport(phase, t.dir)
	report.Bulk = BulkOutcome{t.bulkPath, plan.bulkAction}
	report.Pending = plan.pending
	report.Skipped = answeredInSource(plan)
	report.Unparsable = l.unparsable
	report.Warnings = concat(l.warnings, gatheringWarnings(plan), notes)
	return r.write(plan.edits, report)
}

func concat(lists ...[]string) []string {
	out := []string{}
	for _, l := range lists {
		out = append(out, l...)
	}
	return out
}

// afterCopy is the sources as the copy leaves them on disk, re-parsed from the very bytes it writes.
func afterCopy(sources []*sourceDoc, edits []fileEdit) ([]*sourceDoc, []ParseError) {
	written := map[string]string{}
	for _, e := range edits {
		if e.kind == "write" {
			written[e.path] = e.content
		}
	}
	var docs []*sourceDoc
	var errs []ParseError
	for _, s := range sources {
		content, ok := written[s.path]
		if !ok {
			docs = append(docs, s)
			continue
		}
		if doc, perr := parseDocument(content, s.path); perr != nil {
			errs = append(errs, *perr)
		} else {
			docs = append(docs, doc)
		}
	}
	return docs, errs
}

func (r runner) resolveTarget(input string) (target, *refusal) {
	return r.env.resolveTarget(input, r.env.cwd)
}

// refresh writes exactly one file, the bulk, and never opens a source for writing.
func (r runner) refresh(input string) Report {
	t, ref := r.resolveTarget(input)
	if ref != nil {
		return refusalReport("refresh", input, ref)
	}
	l := r.loadSources(t)
	existing, perr := r.loadBulk(t)
	if perr != nil {
		// Rebuilding over a bulk we cannot read would discard the human's filled Answers.
		report := newReport("refresh", t.dir)
		report.ExitCode = 1
		report.Bulk = BulkOutcome{t.bulkPath, "none"}
		report.Unparsable = []ParseError{*perr}
		report.Warnings = concat(l.warnings, []string{"refusing to rebuild an unreadable bulk: " + perr.Path + ":" + itoa(perr.Line) + " — " + perr.Reason})
		return report
	}
	return r.gather("refresh", t, l, existing, nil)
}

// resolve copies, then rebuilds the bulk from the post-copy sources. No bulk on disk: it gathers, phase "resolve".
func (r runner) resolve(input string) Report {
	t, ref := r.resolveTarget(input)
	if ref != nil {
		return refusalReport("resolve", input, ref)
	}
	if r.ifExists && !r.env.exists(t.bulkPath) {
		report := newReport("resolve", t.dir)
		report.Bulk = BulkOutcome{t.bulkPath, "none"}
		return report
	}
	l := r.loadSources(t)
	existing, perr := r.loadBulk(t)
	if perr != nil {
		report := newReport("resolve", t.dir)
		report.ExitCode = 3
		report.Bulk = BulkOutcome{t.bulkPath, "none"}
		report.Unparsable = []ParseError{*perr}
		report.Warnings = concat(l.warnings)
		return report
	}
	if existing == nil {
		return r.gather("resolve", t, l, nil, []string{"no bulk at " + t.bulkPath + " — nothing to resolve, gathered from the sources"})
	}

	refused := func(unparsable []ParseError, refusedEntries []RefusedEntry) Report {
		report := newReport("resolve", t.dir)
		report.ExitCode = 3
		report.Bulk = BulkOutcome{t.bulkPath, "unchanged"}
		if refusedEntries != nil {
			report.Refused = refusedEntries
		}
		report.Unparsable = unparsable
		report.Warnings = concat(l.warnings, []string{"preflight failed — nothing was written"})
		return report
	}

	// Both plans are computed before the first byte is written.
	plan, failure := planResolve(existing, l.sources, r.relativiser(t.dir), l.unparsable)
	if failure != nil {
		return refused(failure.unparsable, failure.refused)
	}
	post, errs := afterCopy(l.sources, plan.edits)
	if len(errs) > 0 {
		return refused(errs, nil)
	}
	rebuild := planRefresh(post, existing, r.refreshOptions(t))

	report := newReport("resolve", t.dir)
	report.Bulk = BulkOutcome{t.bulkPath, rebuild.bulkAction}
	report.Applied = plan.applied
	report.Pending = rebuild.pending
	report.Skipped = append(append([]SkippedEntry{}, plan.skipped...), answeredInSource(rebuild)...)
	report.Unparsable = l.unparsable
	report.Warnings = concat(l.warnings, gatheringWarnings(rebuild))
	report.FollowUps = plan.followUps
	// Sources first, then the bulk: an exit 4 on the bulk leaves a state a second resolve repairs.
	return r.write(append(append([]fileEdit{}, plan.edits...), rebuild.edits...), report)
}
