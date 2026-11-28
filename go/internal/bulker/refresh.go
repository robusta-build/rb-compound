package bulker

import "sort"

type refreshOptions struct {
	bulkPath   string
	slug       string
	today      string
	relativise func(path string) string // source path as the bulk records it: relative to the bulk, forward slashes
}

type fileEdit struct {
	kind    string // "write" or "delete"
	path    string
	content string
}

type refreshPlan struct {
	edits            []fileEdit
	bulkAction       string
	pending          []EntryRef
	keyless          []EntryRef
	answeredInSource []EntryRef // dropped from the bulk while it carried another answer than the source's
}

// bulkEntryOf: the source owns the question, the bulk carries the answer until it is copied.
func bulkEntryOf(source *entry, previous *entry) *entry {
	resolution := &labelledLine{label: "Resolution", sep: ":"}
	if previous != nil && isFilled(previous.resolution) {
		for _, f := range previous.fields {
			if f.label == "Resolution" {
				resolution = f
				break
			}
		}
	}
	var fields []*labelledLine
	for _, label := range []string{"Proposition", "Rationale", "Rloq", "Route"} {
		for _, f := range source.fields {
			if f.label == label {
				fields = append(fields, f)
				break
			}
		}
	}
	copied := *source
	copied.resolution = resolution.text
	copied.fields = append(fields, resolution)
	return &copied
}

func answeredDifferently(source, previous *entry) bool {
	return previous != nil && isFilled(previous.resolution) && trimJS(previous.resolution) != trimJS(source.resolution)
}

// findPrevious: a keyed entry is found by its key; a keyless one falls back to the legacy identity, source path plus verbatim
// question text — enough here, since a gathering never opens a source for writing.
func findPrevious(previous *bulkDoc, source *entry) *entry {
	if previous == nil {
		return nil
	}
	for _, candidate := range previous.entries {
		if source.key != nil {
			if candidate.key != nil && candidate.key.text == source.key.text {
				return candidate
			}
		} else if candidate.key == nil && candidate.question == source.question {
			return candidate
		}
	}
	return nil
}

// orderSources: the epic first, then by path in English collation — no filesystem ordering reaches the output.
func orderSources(sources []*sourceDoc, relativise func(string) string) []*sourceDoc {
	ordered := append([]*sourceDoc(nil), sources...)
	sort.SliceStable(ordered, func(i, j int) bool {
		a, b := ordered[i], ordered[j]
		rank := func(d *sourceDoc) int {
			if d.kind == kindEpic {
				return 0
			}
			return 1
		}
		if rank(a) != rank(b) {
			return rank(a) < rank(b)
		}
		return compareEN(relativise(a.path), relativise(b.path)) < 0
	})
	return ordered
}

// planRefresh drops every source entry whose Resolution is filled and deletes the bulk when nothing remains.
func planRefresh(sources []*sourceDoc, existing *bulkFile, o refreshOptions) refreshPlan {
	var docs []*bulkDoc
	plan := refreshPlan{}

	for _, source := range orderSources(sources, o.relativise) {
		if source.section == nil || len(source.section.entries) == 0 {
			continue
		}
		sourcePath := o.relativise(source.path)
		var previousDoc *bulkDoc
		if existing != nil {
			for _, d := range existing.docs {
				if d.sourcePath == sourcePath {
					previousDoc = d
					break
				}
			}
		}
		var merged []*entry
		for _, e := range source.section.entries {
			previous := findPrevious(previousDoc, e)
			if isFilled(e.resolution) {
				if answeredDifferently(e, previous) {
					plan.answeredInSource = append(plan.answeredInSource, refOf(e, sourcePath))
				}
				continue
			}
			bulkEntry := bulkEntryOf(e, previous)
			ref := refOf(bulkEntry, sourcePath)
			if bulkEntry.key == nil {
				plan.keyless = append(plan.keyless, ref)
			}
			if !isFilled(bulkEntry.resolution) {
				plan.pending = append(plan.pending, ref)
			}
			merged = append(merged, bulkEntry)
		}
		if len(merged) > 0 {
			docs = append(docs, &bulkDoc{sourcePath: sourcePath, kind: source.kind, infix: source.infix, entries: merged})
		}
	}

	if len(docs) == 0 {
		plan.bulkAction = "none"
		if existing != nil {
			plan.bulkAction = "deleted"
			plan.edits = []fileEdit{{kind: "delete", path: o.bulkPath}}
		}
		return plan
	}

	epicInfix := ""
	for _, d := range docs {
		if d.kind == kindEpic {
			epicInfix = d.infix
			break
		}
	}
	if epicInfix == "" {
		epicInfix = docs[0].infix
	}
	// `Last update` is the only line a same-day rerun would move, so an otherwise identical bulk keeps its stamp and its mtime
	// rather than being rewritten.
	if existing != nil && renderBulk(epicInfix, o.slug, existing.lastUpdate, docs) == existing.text {
		plan.bulkAction = "unchanged"
		return plan
	}
	plan.bulkAction = "written"
	plan.edits = []fileEdit{{kind: "write", path: o.bulkPath, content: renderBulk(epicInfix, o.slug, o.today, docs)}}
	return plan
}
