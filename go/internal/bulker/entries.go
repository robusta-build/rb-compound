package bulker

import "strings"

type draft struct {
	head       *labelledLine
	fields     []*labelledLine
	line       int
	start, end int
}

func valueOf(l *labelledLine) string {
	return strings.Join(append([]string{l.text}, l.continuations...), "\n")
}

func build(d *draft) *entry {
	pick := func(label string) *labelledLine {
		for _, f := range d.fields {
			if f.label == label {
				return f
			}
		}
		return nil
	}
	e := &entry{
		key:      parseKey(d.head.label),
		head:     d.head.label + d.head.sep + d.head.text,
		question: valueOf(d.head),
		span:     span{d.start, d.end},
		headLine: d.head,
		fields:   d.fields,
		line:     d.line,
	}
	if r := pick("Answer"); r != nil {
		e.answer = valueOf(r)
	}
	return e
}

// parseEntries reads the entry blocks of one section body, its field lines read by parseField. An entry is a head line followed by
// its field lines, ended by a blank line, the next head line, or the end of the section. A document fails whole on a `- Word:` line
// the grammar does not model, a field line before any head line, or a duplicate key.
func parseEntries(lines []textLine, path string, parseField func(string) *labelledLine) ([]*entry, *ParseError) {
	var entries []*entry
	var current *draft
	var field *labelledLine

	closeDraft := func() {
		if current != nil {
			entries = append(entries, build(current))
		}
		current, field = nil, nil
	}

	for _, line := range lines {
		if isBlank(line.text) {
			closeDraft()
			continue
		}
		// `### Gaps` / `### Open Questions` are tolerated markers, not content.
		if headingLevel(line.text) >= 3 {
			closeDraft()
			continue
		}
		if head := parseHeadLine(line.text); head != nil {
			closeDraft()
			head.line = line.number
			current = &draft{head: head, line: line.number, start: line.start, end: line.end}
			continue
		}
		if parsed := parseField(line.text); parsed != nil {
			if current == nil {
				return nil, &ParseError{path, line.number, "field line `" + trimJS(line.text) + "` before any entry head"}
			}
			parsed.line = line.number
			current.fields = append(current.fields, parsed)
			current.end = line.end
			field = parsed
			continue
		}
		if unknown := parseUnknownFieldLine(line.text); unknown != nil {
			return nil, &ParseError{path, line.number, "unrecognised field line `- " + unknown.label + unknown.sep + "` inside an entry block"}
		}
		// Continuation of the current field, or of the question when no field came yet.
		if field != nil {
			field.continuations = append(field.continuations, line.text)
			current.end = line.end
			continue
		}
		if current != nil {
			current.head.continuations = append(current.head.continuations, line.text)
			current.end = line.end
			continue
		}
		// Section preamble prose such as the bulk's `Gaps:` / `Open Questions:` markers.
	}
	closeDraft()

	seen := map[string]int{}
	for _, e := range entries {
		if e.key == nil {
			continue
		}
		if previous, ok := seen[e.key.text]; ok {
			return nil, &ParseError{path, e.line, "duplicate key `" + e.key.text + "`, already used at line " + itoa(previous)}
		}
		seen[e.key.text] = e.line
	}
	return entries, nil
}
