package bulker

import "regexp"

var docHeadingRe = regexp.MustCompile(`^### ([A-Za-z]+) OQ \((` + notEOL + `+)\)` + jsSpace + `*$`)

// parseBulk reads `<epic>.bulk.md` back. Only the `### <Kind> OQ (<path>)` subsections carry entries; the `## Story <INFIX>`
// headings are navigation and hold nothing.
func parseBulk(text, path string) (*bulkFile, *ParseError) {
	lines := splitLines(text)
	var docs []*bulkDoc
	var open *bulkDoc
	first := 0

	closeAt := func(upto int) *ParseError {
		if open == nil {
			return nil
		}
		entries, perr := parseEntries(lines[first:upto], path)
		if perr != nil {
			return perr
		}
		open.entries = entries
		docs = append(docs, open)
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
			open = &bulkDoc{sourcePath: m[2], kind: kind}
			first = i + 1
			continue
		}
		if level := headingLevel(line.text); level >= 1 && level <= 3 {
			if perr := closeAt(i); perr != nil {
				return nil, perr
			}
		}
	}
	if perr := closeAt(len(lines)); perr != nil {
		return nil, perr
	}
	return &bulkFile{path: path, text: text, lastUpdate: lastUpdateOf(text), docs: docs}, nil
}
