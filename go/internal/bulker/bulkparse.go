package bulker

import (
	"regexp"
	"strings"
)

var (
	docHeadingRe  = regexp.MustCompile(`^### ([A-Za-z]+) OQ \((` + notEOL + `+)\)` + jsSpace + `*$`)
	epicSlugRe    = regexp.MustCompile(`(?m)^\*\*Epic:\*\*` + jsSpace + `*(` + jsNotSpace + `*)` + jsSpace + `*$`)
	headerYAMLRe  = regexp.MustCompile(`^\*\*Yaml:\*\* ?(` + notEOL + `*)$`)
	storyHeadRe   = regexp.MustCompile(`^## Story (` + notEOL + `*)$`)
	epicHeadingRe = regexp.MustCompile(`^# Epic (` + notEOL + `*)$`)
)

// parseBulk reads the Markdown form `<epic>.bulk.md` back. Only the `### <Kind> OQ (<path>)` subsections carry entries; the
// `## Story <INFIX>` headings are navigation, kept by name so the form renders back byte for byte.
func parseBulk(text, path string) (*bulkFile, *ParseError) {
	lines := splitLines(text)
	bulk := &bulkFile{path: path, text: text, lastUpdate: lastUpdateOf(text)}
	if m := epicSlugRe.FindStringSubmatch(multilineText(text)); m != nil {
		bulk.epicSlug = m[1]
	}
	var open *bulkDoc
	first := 0
	storyName := ""
	inHeader, seenEpic := true, false
	x := newExpansion()

	closeAt := func(upto int) *ParseError {
		if open == nil {
			return nil
		}
		entries, perr := parseEntries(lines[first:upto], path, parseBulkFieldLine)
		if perr != nil {
			return perr
		}
		for _, e := range entries {
			if perr := takeYAMLLine(e, path, x); perr != nil {
				return perr
			}
		}
		open.entries = entries
		bulk.docs = append(bulk.docs, open)
		open = nil
		return nil
	}

	for i, line := range lines {
		if m := docHeadingRe.FindStringSubmatch(line.text); m != nil {
			if perr := closeAt(i); perr != nil {
				return nil, perr
			}
			kind := docKindFromBulkHeading(m[1])
			if kind == "" {
				return nil, &ParseError{path, line.number, "unknown bulk subsection `" + m[1] + " OQ`"}
			}
			open = &bulkDoc{sourcePath: m[2], kind: kind, storyName: storyName}
			first = i + 1
			inHeader = false
			continue
		}
		level := headingLevel(line.text)
		if level == 1 && !seenEpic {
			seenEpic = true
			if m := epicHeadingRe.FindStringSubmatch(line.text); m != nil {
				bulk.epicInfix = m[1]
			}
		}
		if level == 2 {
			inHeader = false
			storyName = ""
			if m := storyHeadRe.FindStringSubmatch(line.text); m != nil {
				storyName = m[1]
			}
		}
		if level >= 1 && level <= 3 {
			if perr := closeAt(i); perr != nil {
				return nil, perr
			}
		}
		if m := headerYAMLRe.FindStringSubmatch(line.text); inHeader && m != nil {
			fields, reason := parseFlowMapping(m[1], x)
			if reason != "" {
				return nil, &ParseError{path, line.number, "`**Yaml:**` " + reason}
			}
			bulk.extras = fields.without(rebuiltKeys...)
		}
	}
	if perr := closeAt(len(lines)); perr != nil {
		return nil, perr
	}
	return bulk, nil
}

// takeYAMLLine moves the entry's `- Yaml:` line into its extras.
func takeYAMLLine(e *entry, path string, x *expansion) *ParseError {
	var kept []*labelledLine
	seen := false
	for _, f := range e.fields {
		if f.label != "Yaml" {
			kept = append(kept, f)
			continue
		}
		if seen {
			return &ParseError{path, f.line, "two `- Yaml:` lines in one entry"}
		}
		seen = true
		fields, reason := parseFlowMapping(strings.TrimSpace(markdownValue(f)), x)
		if reason != "" {
			return &ParseError{path, f.line, "`- Yaml:` " + reason}
		}
		e.extras = fields.without(entryTextKeys...)
	}
	e.fields = kept
	return nil
}
