package bulker

// resolutionCopy is one source entry receiving the bulk's Resolution field verbatim.
type resolutionCopy struct {
	entry      *entry
	resolution *labelledLine
}

// fieldLines groups the entry's lines by field, head first, as the parser consumed them.
func fieldLines(lines []textLine, e *entry) []struct {
	field *labelledLine
	lines []textLine
} {
	var own []textLine
	for _, line := range lines {
		if line.start >= e.span.start && line.start < e.span.end {
			own = append(own, line)
		}
	}
	cursor := 1 + len(e.headLine.continuations)
	var out []struct {
		field *labelledLine
		lines []textLine
	}
	for _, f := range e.fields {
		end := min(cursor+1+len(f.continuations), len(own))
		taken := own[min(cursor, len(own)):end]
		cursor += len(taken)
		out = append(out, struct {
			field *labelledLine
			lines []textLine
		}{f, taken})
	}
	return out
}

func copySplice(lines []textLine, fallbackEol string, c resolutionCopy) splice {
	for _, group := range fieldLines(lines, c.entry) {
		if group.field.label != "Resolution" {
			continue
		}
		first, last := group.lines[0], group.lines[len(group.lines)-1]
		lineEol := first.eol
		if lineEol == "" {
			lineEol = fallbackEol
		}
		line := &labelledLine{label: "Resolution", sep: group.field.sep, text: c.resolution.text, continuations: c.resolution.continuations}
		return splice{first.start, last.start + len(last.text), renderLine(line, lineEol)}
	}
	var lastLine textLine
	for _, line := range lines {
		if line.start < c.entry.span.end {
			lastLine = line
		}
	}
	lineEol := lastLine.eol
	if lineEol == "" {
		lineEol = fallbackEol
	}
	rendered := renderLine(&labelledLine{label: "Resolution", sep: c.resolution.sep, text: c.resolution.text, continuations: c.resolution.continuations}, lineEol)
	if lastLine.eol == "" {
		return splice{lastLine.end, lastLine.end, lineEol + rendered}
	}
	return splice{lastLine.end, lastLine.end, rendered + lineEol}
}

// editDocument is the document text with each copy's Resolution written into its entry, every other byte kept.
func editDocument(doc *sourceDoc, copies []resolutionCopy) string {
	if len(copies) == 0 {
		return doc.text
	}
	lines := splitLines(doc.text)
	fallback := detectEol(doc.text)
	splices := make([]splice, len(copies))
	for i, c := range copies {
		splices[i] = copySplice(lines, fallback, c)
	}
	return applySplices(doc.text, splices)
}
