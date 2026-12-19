package bulker

// mergeForms is the bulk the forms on disk give together: the order, texts and sources of the Markdown form, an Answer filled in
// either form, the keys of both with the YAML value winning. conflicts names each entry filled with two different Answers. A form
// alone is read as it is; nil when no form is on disk.
func mergeForms(md, yml *bulkFile) (merged *bulkFile, conflicts []RefusedEntry) {
	if md == nil {
		return yml, nil
	}
	if yml == nil {
		return md, nil
	}
	fromYAML := map[string]*entry{}
	for _, doc := range yml.docs {
		for _, e := range doc.entries {
			fromYAML[e.key.text] = e
		}
	}
	merged = &bulkFile{lastUpdate: md.lastUpdate, epicSlug: md.epicSlug, epicInfix: md.epicInfix, version: yml.version, extras: md.extras.union(yml.extras)}
	taken := map[string]bool{}
	for _, doc := range md.docs {
		copied := *doc
		copied.entries = nil
		for _, e := range doc.entries {
			other := fromYAML[keyText(e)]
			if e.key == nil || other == nil {
				copied.entries = append(copied.entries, e)
				continue
			}
			taken[e.key.text] = true
			both, conflict := mergeEntry(e, other)
			if conflict {
				conflicts = append(conflicts, RefusedEntry{refOf(e, doc.sourcePath), "conflict", refusalLabels["conflict"]})
			}
			copied.entries = append(copied.entries, both)
		}
		merged.docs = append(merged.docs, &copied)
	}
	for _, doc := range yml.docs {
		for _, e := range doc.entries {
			if !taken[e.key.text] {
				docFor(merged, doc).entries = append(docFor(merged, doc).entries, e)
			}
		}
	}
	return merged, conflicts
}

// docFor is the document of merged with the source path of like, appended when merged has none.
func docFor(merged *bulkFile, like *bulkDoc) *bulkDoc {
	for _, doc := range merged.docs {
		if doc.sourcePath == like.sourcePath {
			return doc
		}
	}
	doc := &bulkDoc{sourcePath: like.sourcePath, kind: like.kind, infix: like.infix}
	merged.docs = append(merged.docs, doc)
	return doc
}

// mergeEntry is the Markdown entry with the Answer of the YAML one when only that one is filled, and the keys of both.
func mergeEntry(md, yml *entry) (*entry, bool) {
	out := *md
	out.extras = md.extras.union(yml.extras)
	mdFilled, ymlFilled := isFilled(md.answer), isFilled(yml.answer)
	if mdFilled && ymlFilled {
		return &out, trimJS(md.answer) != trimJS(yml.answer)
	}
	if !ymlFilled {
		return &out, false
	}
	answer := fieldOf(yml, "Answer")
	out.fields = nil
	replaced := false
	for _, f := range md.fields {
		if f.label == "Answer" && !replaced {
			f, replaced = answer, true
		}
		out.fields = append(out.fields, f)
	}
	if !replaced {
		out.fields = append(out.fields, answer)
	}
	out.answer = yml.answer
	return &out, false
}
