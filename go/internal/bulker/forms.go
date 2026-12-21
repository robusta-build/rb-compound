package bulker

import "os"

// onDisk is each form of the bulk as read from disk, nil when absent.
type onDisk struct {
	md, yml *bulkFile
}

func (o onDisk) none() bool { return o.md == nil && o.yml == nil }

// formSet is the forms a run writes: the forms asked and every form on disk.
type formSet struct {
	md, yaml bool
}

func formsOf(asked []Form, on onDisk) formSet {
	set := formSet{md: on.md != nil, yaml: on.yml != nil}
	for _, form := range asked {
		set.md = set.md || form == FormMarkdown
		set.yaml = set.yaml || form == FormYAML
	}
	return set
}

func readForm(path string, parse func(text, path string) (*bulkFile, *ParseError)) (*bulkFile, *ParseError) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, &ParseError{path, 1, "cannot read the file: " + err.Error()}
	}
	return parse(string(data), path)
}

// loadForms reads every form on disk before anything is written.
func (r runner) loadForms(t target) (onDisk, []ParseError) {
	var on onDisk
	var errs []ParseError
	if r.env.exists(t.bulkPath) {
		md, perr := readForm(t.bulkPath, parseBulk)
		if perr != nil {
			errs = append(errs, *perr)
		}
		on.md = md
	}
	if r.env.exists(t.yamlPath) {
		yml, perr := readForm(t.yamlPath, parseYAMLBulk)
		if perr != nil {
			errs = append(errs, *perr)
		}
		on.yml = yml
	}
	return on, errs
}

// formsView is what both forms render: the entries, the keys bulker keeps, the Markdown header and the epic's fields.
type formsView struct {
	docs      []*bulkDoc
	extras    yamlFields
	epicInfix string
	epicSlug  string
	header    epicHeader
}

func (v formsView) yaml(version string) string {
	return renderYAMLBulk(version, v.header, v.extras, v.docs)
}

type formsPlan struct {
	edits   []fileEdit
	md      BulkOutcome
	yaml    *BulkOutcome
	refused []RefusedEntry
}

func outcomes(t target, write formSet, action string) (BulkOutcome, *BulkOutcome) {
	md := BulkOutcome{t.bulkPath, "none"}
	if write.md {
		md.Action = action
	}
	if !write.yaml {
		return md, nil
	}
	return md, &BulkOutcome{t.yamlPath, action}
}

// planForms renders each form of write; the Markdown form refuses a YAML text it cannot carry, and nothing is planned then.
func (r runner) planForms(t target, view formsView, on onDisk, write formSet) formsPlan {
	plan := formsPlan{}
	plan.md, plan.yaml = outcomes(t, write, "none")
	if write.md {
		if plan.refused = unrepresentableEntries(view.docs); len(plan.refused) > 0 {
			return plan
		}
		render := func(stamp string) string {
			return renderBulk(view.epicInfix, view.epicSlug, stamp, view.extras, view.docs)
		}
		stamp := ""
		if on.md != nil {
			stamp = on.md.lastUpdate
		}
		var edit *fileEdit
		plan.md.Action, edit = formEdit(t.bulkPath, entryCount(view.docs) > 0, on.md, render, stamp, r.today)
		plan.edits = appendEdit(plan.edits, edit)
	}
	if write.yaml {
		stamp := ""
		if on.yml != nil {
			stamp = on.yml.version
		}
		var edit *fileEdit
		plan.yaml.Action, edit = formEdit(t.yamlPath, yamlEntryCount(view.docs) > 0, on.yml, view.yaml, stamp, r.version)
		plan.edits = appendEdit(plan.edits, edit)
	}
	return plan
}

func appendEdit(edits []fileEdit, edit *fileEdit) []fileEdit {
	if edit == nil {
		return edits
	}
	return append(edits, *edit)
}

// formEdit decides the write of one form: deleted when it would hold no entry, unchanged when rendered with its own stamp it gives
// its bytes back, else written with the run's stamp.
func formEdit(path string, holds bool, existing *bulkFile, render func(stamp string) string, oldStamp, stamp string) (string, *fileEdit) {
	switch {
	case !holds && existing == nil:
		return "none", nil
	case !holds:
		return "deleted", &fileEdit{kind: "delete", path: path}
	case existing != nil && render(oldStamp) == existing.text:
		return "unchanged", nil
	}
	return "written", &fileEdit{kind: "write", path: path, content: render(stamp)}
}

func entryCount(docs []*bulkDoc) int {
	n := 0
	for _, doc := range docs {
		n += len(doc.entries)
	}
	return n
}

func yamlEntryCount(docs []*bulkDoc) int {
	n := 0
	for _, doc := range docs {
		for _, e := range doc.entries {
			if leftOutOfYAML(e, doc.sourcePath) == "" {
				n++
			}
		}
	}
	return n
}

func unrepresentableEntries(docs []*bulkDoc) []RefusedEntry {
	var refused []RefusedEntry
	for _, doc := range docs {
		for _, e := range doc.entries {
			if unrepresentableLine(e) != nil {
				refused = append(refused, RefusedEntry{refOf(e, doc.sourcePath), "unrepresentable", refusalLabels["unrepresentable"]})
			}
		}
	}
	return refused
}

// leftOutWarnings names each keyless entry once, as left out of the YAML form when the run writes it, and each entry whose text is
// not UTF-8 when the run writes the YAML form.
func leftOutWarnings(docs []*bulkDoc, yamlWritten bool) []string {
	var out []string
	for _, doc := range docs {
		for _, e := range doc.entries {
			switch leftOutOfYAML(e, doc.sourcePath) {
			case "keyless":
				warning := "keyless entry carried on its legacy identity: `" + e.head + "` in " + doc.sourcePath + " — key it before `bulker resolve`"
				if yamlWritten {
					warning += " — left out of the YAML form"
				}
				out = append(out, warning)
			case "utf8":
				if yamlWritten {
					out = append(out, "entry `"+e.head+"` in "+doc.sourcePath+" holds a text that is not UTF-8 — left out of the YAML form")
				}
			}
		}
	}
	return out
}

func pendingOf(docs []*bulkDoc) []EntryRef {
	pending := []EntryRef{}
	for _, doc := range docs {
		for _, e := range doc.entries {
			if !isFilled(e.answer) {
				pending = append(pending, refOf(e, doc.sourcePath))
			}
		}
	}
	return pending
}
