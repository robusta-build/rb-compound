package bulker

const canonicalHeading = "Open Questions & Gaps"

// legacyHeadings used to hold doubts and no longer count as a section: they carry the abandoned `Q1 : … / Note : lgtm` shape.
var legacyHeadings = map[string]bool{
	"open questions":        true,
	"gaps":                  true,
	"gaps / open questions": true,
	"open questions / gaps": true,
	"questions ouvertes":    true,
}

// headingLevel is the number of `#` of a Markdown heading line, 0 when the line is no heading.
func headingLevel(text string) int {
	n := 0
	for n < len(text) && text[n] == '#' {
		n++
	}
	if n >= 1 && n <= 6 && n < len(text) && text[n] == ' ' {
		return n
	}
	return 0
}

// scanHeadings finds the canonical and legacy level-two doubt headings of a text.
func scanHeadings(lines []textLine) (canonical, legacy []textLine) {
	for _, line := range lines {
		if headingLevel(line.text) != 2 {
			continue
		}
		label := trimJS(line.text[3:])
		if label == canonicalHeading {
			canonical = append(canonical, line)
		} else if legacyHeadings[lowerASCII(label)] {
			legacy = append(legacy, line)
		}
	}
	return canonical, legacy
}

func lowerASCII(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}

// sectionSpan runs from its heading to the next level-one or level-two heading, or to the end of the text.
func sectionSpan(lines []textLine, heading textLine) span {
	for i := heading.number; i < len(lines); i++ {
		if level := headingLevel(lines[i].text); level == 1 || level == 2 {
			return span{heading.start, lines[i].start}
		}
	}
	return span{heading.start, lines[len(lines)-1].end}
}

// bodyLines are the lines strictly inside a span, heading excluded.
func bodyLines(lines []textLine, heading textLine, s span) []textLine {
	var out []textLine
	for _, line := range lines {
		if line.start >= heading.end && line.end <= s.end && line.start < s.end {
			out = append(out, line)
		}
	}
	return out
}
