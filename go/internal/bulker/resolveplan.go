package bulker

import (
	"fmt"
	"strings"
)

var refusalLabels = map[string]string{
	"no-key":          "no key — key it in its source by hand, resolve never guesses",
	"drift":           "question no longer matches its source — run `bulker <target>`, then re-read the question",
	"conflict":        "filled with two different Answers in the YAML and the Markdown form — keep one",
	"unrepresentable": "a YAML text the Markdown cannot carry: a blank line, a line the entry grammar reads, a CR, U+2028 or U+2029 — keep it one paragraph",
}

func slugOf(sourcePath string) string {
	normalised := strings.ReplaceAll(sourcePath, `\`, "/")
	return stemSuffixRe.ReplaceAllString(normalised[strings.LastIndex(normalised, "/")+1:], "")
}

func followUpCommand(kind docKind, slug string) string {
	switch kind {
	case kindEpic:
		return "epicman resolve " + slug
	case kindStory:
		return "storyman resolve " + slug
	case kindDesign:
		return "designman resolve " + slug
	}
	return "storyman update " + slug + " avec brainstorm"
}

func followUpOf(kind docKind, path string, count int) string {
	entries := "1 entry"
	if count != 1 {
		entries = fmt.Sprintf("%d entries", count)
	}
	return fmt.Sprintf("%s — %s answered in %s", followUpCommand(kind, slugOf(path)), entries, path)
}

type resolvePlan struct {
	edits     []fileEdit
	applied   []EntryRef
	pending   []EntryRef
	skipped   []SkippedEntry
	followUps []string
}

type preflightFailure struct {
	unparsable []ParseError
	refused    []RefusedEntry
}

type lookupFunc func(doc *bulkDoc, e *entry) *entry

// sameKey reads two keys as the TypeScript `a.key?.text === b.key?.text` does: two keyless entries match.
func sameKey(a, b *entry) bool {
	if a.key == nil || b.key == nil {
		return a.key == nil && b.key == nil
	}
	return a.key.text == b.key.text
}

func toApply(doc *bulkDoc, e *entry, lookup lookupFunc) bool {
	if !isFilled(e.answer) {
		return false
	}
	source := lookup(doc, e)
	return source == nil || !isFilled(source.answer)
}

func preflight(bulk *bulkFile, lookup lookupFunc, unparsable []ParseError) *preflightFailure {
	refused := []RefusedEntry{}
	for _, doc := range bulk.docs {
		for _, e := range doc.entries {
			if !toApply(doc, e, lookup) {
				continue
			}
			ref := refOf(e, doc.sourcePath)
			if e.key == nil {
				// A wrong match is the one failure that destroys real work, so `resolve` never guesses.
				refused = append(refused, RefusedEntry{ref, "no-key", refusalLabels["no-key"]})
			} else if source := lookup(doc, e); source != nil && markdownValue(source.headLine) != markdownValue(e.headLine) {
				refused = append(refused, RefusedEntry{ref, "drift", refusalLabels["drift"]})
			} else if answer := fieldOf(e, "Answer"); source != nil && answer != nil && answer.yaml != nil && !representable(*answer.yaml) {
				refused = append(refused, RefusedEntry{ref, "unrepresentable", refusalLabels["unrepresentable"]})
			}
		}
	}
	if len(refused) > 0 || len(unparsable) > 0 {
		return &preflightFailure{unparsable, refused}
	}
	return nil
}

// planResolve copies only into an empty source Answer, after a preflight over the entries to apply.
func planResolve(bulk *bulkFile, sources []*sourceDoc, relativise func(string) string, unparsable []ParseError) (resolvePlan, *preflightFailure) {
	byPath := map[string]*sourceDoc{}
	for _, s := range sources {
		byPath[relativise(s.path)] = s
	}
	lookup := func(doc *bulkDoc, e *entry) *entry {
		source := byPath[doc.sourcePath]
		if source == nil || source.section == nil {
			return nil
		}
		for _, candidate := range source.section.entries {
			if sameKey(candidate, e) {
				return candidate
			}
		}
		return nil
	}

	if failure := preflight(bulk, lookup, unparsable); failure != nil {
		return resolvePlan{}, failure
	}

	plan := resolvePlan{}
	for _, doc := range bulk.docs {
		var copies []answerCopy
		for _, e := range doc.entries {
			ref := refOf(e, doc.sourcePath)
			if !isFilled(e.answer) {
				plan.pending = append(plan.pending, ref)
				plan.skipped = append(plan.skipped, SkippedEntry{ref, "empty-answer"})
				continue
			}
			source := lookup(doc, e)
			if source == nil {
				plan.skipped = append(plan.skipped, SkippedEntry{ref, "not-in-source"})
				continue
			}
			// The rebuild drops it and names it when the answers differ: one reporter only.
			if isFilled(source.answer) {
				continue
			}
			var answer *labelledLine
			for _, f := range e.fields {
				if f.label == "Answer" {
					answer = f
				}
			}
			copies = append(copies, answerCopy{source, answer})
			plan.applied = append(plan.applied, ref)
		}
		if len(copies) == 0 {
			continue
		}
		source := byPath[doc.sourcePath]
		plan.edits = append(plan.edits, fileEdit{kind: "write", path: source.path, content: editDocument(source, copies)})
		plan.followUps = append(plan.followUps, followUpOf(source.kind, doc.sourcePath, len(copies)))
	}
	return plan, nil
}
