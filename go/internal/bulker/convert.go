package bulker

import "strings"

func formOfFile(name string) Form {
	switch {
	case strings.HasSuffix(name, bulkSuffix):
		return FormMarkdown
	case strings.HasSuffix(name, bulkYAMLSuffix):
		return FormYAML
	}
	return ""
}

// formsByFlag reads the value of `--to`.
var formsByFlag = map[string]Form{"yaml": FormYAML, "md": FormMarkdown}

// convertRefusal is why bulkFile cannot be converted into to, "" when it can.
func convertRefusal(bulkFile string, to Form) string {
	from := formOfFile(bulkFile)
	switch {
	case to != FormYAML && to != FormMarkdown:
		return "--to takes yaml or md, got " + string(to)
	case from == "":
		return "convert takes an <epic>.bulk.md or an <epic>.bulk.yaml, got " + bulkFile
	case from == to:
		return bulkFile + " is already the " + formName(to) + " form"
	}
	return ""
}

func formName(form Form) string {
	if form == FormYAML {
		return "YAML"
	}
	return "Markdown"
}

func firstKeyInfixOf(docs []*bulkDoc) string {
	for _, doc := range docs {
		for _, e := range doc.entries {
			if e.key != nil {
				return e.key.infix
			}
		}
	}
	return ""
}

// convert builds the bulk from every form on disk and the epic, reads no source, writes the to form and rewrites the other forms
// on disk.
func (r runner) convert(input string, to Form) Report {
	if refusal := convertRefusal(input, to); refusal != "" {
		report := newReport("convert", input)
		report.ExitCode = 1
		report.Warnings = []string{refusal}
		return report
	}
	t, ref := r.resolveTarget(input)
	if ref != nil {
		return refusalReport("convert", input, ref)
	}
	on, errs := r.loadForms(t)
	write := formsOf([]Form{to}, on)
	if len(errs) > 0 {
		return unreadableReport("convert", t, write, 1, errs, refusingLines(errs))
	}
	merged, conflicts := mergeForms(on.md, on.yml)
	if len(conflicts) > 0 {
		return refusedWrite("convert", t, write, conflicts, nil)
	}
	header := r.epicHeaderOf(t)
	view := formsView{docs: merged.docs, extras: merged.extras, epicInfix: merged.epicInfix, epicSlug: merged.epicSlug, header: header}
	if on.md == nil {
		view.epicSlug = t.slug
		view.epicInfix = header.infix
		if view.epicInfix == "" {
			view.epicInfix = merged.epicInfix
		}
		if view.epicInfix == "" {
			view.epicInfix = firstKeyInfixOf(merged.docs)
		}
	}
	forms := r.planForms(t, view, on, write)
	if len(forms.refused) > 0 {
		return refusedWrite("convert", t, write, forms.refused, nil)
	}
	report := newReport("convert", t.dir)
	report.Bulk, report.BulkYaml = forms.md, forms.yaml
	report.Pending = pendingOf(merged.docs)
	report.Warnings = leftOutWarnings(merged.docs, write.yaml)
	return r.write(forms.edits, report)
}
