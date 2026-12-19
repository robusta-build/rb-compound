package bulker

import "sort"

type fileEdit struct {
	kind    string // "write" or "delete"
	path    string
	content string
}

type refreshPlan struct {
	docs             []*bulkDoc
	epicInfix        string // the Markdown `# Epic`: the epic's infix, else the first document's
	pending          []EntryRef
	answeredInSource []EntryRef // dropped from the bulk while it carried another answer than the source's
	duplicates       []string   // a key met in two documents: the later occurrence is dropped
}

// bulkEntryOf: the source owns the question and its rbc, the bulk carries the answer and the unknown keys until it is copied.
func bulkEntryOf(source *entry, previous *entry, rbc string) *entry {
	answer := &labelledLine{label: "Answer", sep: ":"}
	if previous != nil && isFilled(previous.answer) {
		for _, f := range previous.fields {
			if f.label == "Answer" {
				answer = f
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
	copied.answer = answer.text
	copied.fields = append(fields, answer)
	copied.extras = nil
	if previous != nil {
		copied.extras = previous.extras.without("rbc")
	}
	if rbc != "" {
		copied.extras = append(yamlFields{{"rbc", plainString(rbc)}}, copied.extras...)
	}
	return &copied
}

func answeredDifferently(source, previous *entry) bool {
	return previous != nil && isFilled(previous.answer) && trimJS(previous.answer) != trimJS(source.answer)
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

func keyText(e *entry) string {
	if e.key == nil {
		return ""
	}
	return e.key.text
}

// keyOwners maps each key to the source that keeps it: the epic, then the story, the design, the brainstorm, by path within a kind.
func keyOwners(sources []*sourceDoc, relativise func(string) string) map[string]*sourceDoc {
	rank := map[docKind]int{kindEpic: 0, kindStory: 1, kindDesign: 2, kindBrainstorm: 3}
	ordered := orderSources(sources, relativise)
	sort.SliceStable(ordered, func(i, j int) bool { return rank[ordered[i].kind] < rank[ordered[j].kind] })
	owners := map[string]*sourceDoc{}
	for _, source := range ordered {
		if source.section == nil {
			continue
		}
		for _, e := range source.section.entries {
			if e.key != nil && owners[e.key.text] == nil {
				owners[e.key.text] = source
			}
		}
	}
	return owners
}

// planRefresh is the bulk the sources give, every source entry whose Answer is filled dropped, the Answers and unknown keys of
// previous kept.
func planRefresh(sources []*sourceDoc, existing *bulkFile, relativise func(string) string) refreshPlan {
	var docs []*bulkDoc
	plan := refreshPlan{pending: []EntryRef{}}
	owners := keyOwners(sources, relativise)

	for _, source := range orderSources(sources, relativise) {
		if source.section == nil || len(source.section.entries) == 0 {
			continue
		}
		sourcePath := relativise(source.path)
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
			if owner := owners[keyText(e)]; e.key != nil && owner != source {
				plan.duplicates = append(plan.duplicates, "key `"+e.key.text+"` is in "+sourcePath+" and in "+relativise(owner.path)+" — the bulk keeps "+relativise(owner.path)+"'s")
				continue
			}
			previous := findPrevious(previousDoc, e)
			if isFilled(e.answer) {
				if answeredDifferently(e, previous) {
					plan.answeredInSource = append(plan.answeredInSource, refOf(e, sourcePath))
				}
				continue
			}
			bulkEntry := bulkEntryOf(e, previous, source.rbc)
			ref := refOf(bulkEntry, sourcePath)
			if !isFilled(bulkEntry.answer) {
				plan.pending = append(plan.pending, ref)
			}
			merged = append(merged, bulkEntry)
		}
		if len(merged) > 0 {
			docs = append(docs, &bulkDoc{sourcePath: sourcePath, kind: source.kind, infix: source.infix, entries: merged})
		}
	}

	plan.docs = docs
	for _, d := range docs {
		if d.kind == kindEpic {
			plan.epicInfix = d.infix
			break
		}
	}
	if plan.epicInfix == "" && len(docs) > 0 {
		plan.epicInfix = docs[0].infix
	}
	return plan
}
