package bulker

import (
	"os"
	"strings"
)

type runner struct {
	env      targetEnv
	today    string
	version  string
	dryRun   bool
	ifExists bool
}

type loaded struct {
	sources         []*sourceDoc
	unparsable      []ParseError
	unopenedFolders []ParseError
	warnings        []string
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

func (r runner) loadSources(t target) loaded {
	paths, unopened := r.scanSources(t.dir)
	l := loaded{unopenedFolders: unopened}
	for _, path := range paths {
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

// gatheringWarnings names each keyless entry once, so it can be keyed by hand before `resolve` needs it, then the duplicate keys.
func gatheringWarnings(plan refreshPlan, yamlWritten bool) []string {
	return append(leftOutWarnings(plan.docs, yamlWritten), plan.duplicates...)
}

func answeredInSource(plan refreshPlan) []SkippedEntry {
	var out []SkippedEntry
	for _, ref := range plan.answeredInSource {
		out = append(out, SkippedEntry{ref, "answered-in-source"})
	}
	return out
}

const (
	noFormMessage       = "a gathering names its form: --yaml, --markdown, or --if-exists to rebuild the forms on disk"
	refusedWriteMessage = "refused entries — nothing was written"
)

// unreadableReport refuses a run that finds a form it cannot read: rebuilding over it would discard the Answers typed there.
func unreadableReport(phase Phase, t target, write formSet, code int, errs []ParseError, warnings []string) Report {
	report := newReport(phase, t.dir)
	report.ExitCode = code
	report.Bulk, report.BulkYaml = outcomes(t, write, "none")
	report.Unparsable = errs
	report.Warnings = warnings
	return report
}

func refusingLines(errs []ParseError) []string {
	var out []string
	for _, e := range errs {
		out = append(out, "refusing to rebuild an unreadable bulk: "+e.Path+":"+itoa(e.Line)+" — "+e.Reason)
	}
	return out
}

// refusedWrite refuses a gathering or a conversion over conflicting Answers or a text the Markdown cannot carry.
func refusedWrite(phase Phase, t target, write formSet, refused []RefusedEntry, warnings []string) Report {
	report := newReport(phase, t.dir)
	report.ExitCode = 1
	report.Bulk, report.BulkYaml = outcomes(t, write, "none")
	report.Refused = refused
	report.Warnings = concat(warnings, []string{refusedWriteMessage})
	return report
}

func (r runner) bulkOf(t target, sources []*sourceDoc, previous *bulkFile, withYAML bool) (refreshPlan, formsView) {
	plan := planRefresh(sources, previous, r.relativiser(t.dir))
	view := formsView{docs: plan.docs, epicInfix: plan.epicInfix, epicSlug: t.slug}
	if previous != nil {
		view.extras = previous.extras
	}
	if withYAML {
		view.header = r.epicHeaderOf(t)
	}
	return plan, view
}

func gatheringReport(phase Phase, t target, l loaded, plan refreshPlan, withYAML bool) Report {
	report := newReport(phase, t.dir)
	report.Pending = plan.pending
	report.Skipped = answeredInSource(plan)
	report.Unparsable = l.unparsable
	report.Warnings = concat(l.warnings, gatheringWarnings(plan, withYAML))
	return report
}

// gather writes each form of write from the sources; it never opens a source for writing.
func (r runner) gather(phase Phase, t target, l loaded, previous *bulkFile, on onDisk, write formSet, notes []string) Report {
	plan, view := r.bulkOf(t, l.sources, previous, write.yaml)
	forms := r.planForms(t, view, on, write)
	if len(forms.refused) > 0 {
		return refusedWrite(phase, t, write, forms.refused, l.warnings)
	}
	report := gatheringReport(phase, t, l, plan, write.yaml)
	report.Bulk, report.BulkYaml = forms.md, forms.yaml
	report.Warnings = append(report.Warnings, notes...)
	return r.write(forms.edits, report)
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

func knownForms(forms []Form) bool {
	for _, form := range forms {
		if form != FormYAML && form != FormMarkdown {
			return false
		}
	}
	return true
}

func (r runner) noFormOnDisk(phase Phase, t target, write formSet) (Report, bool) {
	if !r.ifExists || r.env.exists(t.bulkPath) || r.env.exists(t.yamlPath) {
		return Report{}, false
	}
	report := newReport(phase, t.dir)
	report.Bulk, report.BulkYaml = outcomes(t, write, "none")
	return report, true
}

// refresh writes the forms asked and every form on disk, and never opens a source for writing.
func (r runner) refresh(input string, asked []Form) Report {
	if (len(asked) == 0 && !r.ifExists) || !knownForms(asked) {
		report := newReport("refresh", input)
		report.ExitCode = 1
		report.Warnings = []string{noFormMessage}
		return report
	}
	t, ref := r.resolveTarget(input)
	if ref != nil {
		return refusalReport("refresh", input, ref)
	}
	if report, done := r.noFormOnDisk("refresh", t, formsOf(asked, onDisk{})); done {
		return report
	}
	l := r.loadSources(t)
	on, errs := r.loadForms(t)
	write := formsOf(asked, on)
	if len(errs) > 0 {
		return unreadableReport("refresh", t, write, 1, errs, concat(l.warnings, refusingLines(errs)))
	}
	previous, conflicts := mergeForms(on.md, on.yml)
	if len(conflicts) > 0 {
		return refusedWrite("refresh", t, write, conflicts, l.warnings)
	}
	return r.gather("refresh", t, l, previous, on, write, nil)
}

// resolve copies, then rebuilds each form on disk from the post-copy sources. No form on disk: it gathers the Markdown form, phase
// "resolve".
func (r runner) resolve(input string) Report {
	t, ref := r.resolveTarget(input)
	if ref != nil {
		return refusalReport("resolve", input, ref)
	}
	if report, done := r.noFormOnDisk("resolve", t, formSet{}); done {
		return report
	}
	l := r.loadSources(t)
	on, errs := r.loadForms(t)
	if len(errs) > 0 {
		found := formSet{md: r.env.exists(t.bulkPath), yaml: r.env.exists(t.yamlPath)}
		return unreadableReport("resolve", t, found, 3, errs, concat(l.warnings))
	}
	if on.none() {
		return r.gather("resolve", t, l, nil, on, formSet{md: true}, []string{"no bulk at " + t.bulkPath + " — nothing to resolve, gathered from the sources"})
	}
	write := formsOf(nil, on)

	refused := func(unparsable []ParseError, refusedEntries []RefusedEntry) Report {
		report := newReport("resolve", t.dir)
		report.ExitCode = 3
		report.Bulk, report.BulkYaml = outcomes(t, write, "unchanged")
		if refusedEntries != nil {
			report.Refused = refusedEntries
		}
		report.Unparsable = unparsable
		report.Warnings = concat(l.warnings, []string{"preflight failed — nothing was written"})
		return report
	}

	existing, conflicts := mergeForms(on.md, on.yml)
	if len(conflicts) > 0 {
		return refused(nil, conflicts)
	}
	// Every plan is computed before the first byte is written.
	plan, failure := planResolve(existing, l.sources, r.relativiser(t.dir), l.unparsable)
	if failure != nil {
		return refused(failure.unparsable, failure.refused)
	}
	post, errs := afterCopy(l.sources, plan.edits)
	if len(errs) > 0 {
		return refused(errs, nil)
	}
	rebuild, view := r.bulkOf(t, post, existing, write.yaml)
	forms := r.planForms(t, view, on, write)
	if len(forms.refused) > 0 {
		return refused(nil, forms.refused)
	}

	report := newReport("resolve", t.dir)
	report.Bulk, report.BulkYaml = forms.md, forms.yaml
	report.Applied = plan.applied
	report.Pending = rebuild.pending
	report.Skipped = append(append([]SkippedEntry{}, plan.skipped...), answeredInSource(rebuild)...)
	report.Unparsable = l.unparsable
	report.Warnings = concat(l.warnings, gatheringWarnings(rebuild, write.yaml))
	report.FollowUps = plan.followUps
	// Sources first, then the forms: an exit 4 on a form leaves a state a second resolve repairs.
	return r.write(append(append([]fileEdit{}, plan.edits...), forms.edits...), report)
}
