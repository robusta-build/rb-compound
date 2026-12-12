package bulker

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/robusta-build/rb-compound/go/internal/infix"
)

// jsSpaceSet is the JavaScript space set, the one `\s` and `trim()` cover: RE2 `\s` is ASCII only.
const jsSpaceSet = `\t\n\v\f\r \x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`

const (
	jsSpace    = `[` + jsSpaceSet + `]`
	jsNotSpace = `[^` + jsSpaceSet + `]`
	// notEOL is the JavaScript `.`: no line terminator, U+2028 and U+2029 included.
	notEOL = `[^\n\r\x{2028}\x{2029}]`
)

func isJSSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0x00a0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	return r >= 0x2000 && r <= 0x200a
}

func trimJS(s string) string { return strings.TrimFunc(s, isJSSpace) }

var blankLine = regexp.MustCompile(`^` + jsSpace + `*-?` + jsSpace + `*$`)

// isBlank is a blank line, or an empty bullet an editor's list continuation leaves where a blank line was meant.
func isBlank(text string) bool { return blankLine.MatchString(text) }

type textLine struct {
	text   string // without its line ending
	eol    string // "\r\n", "\n", "\r", or "" at the end of the text
	start  int    // byte offset of the first byte
	end    int    // byte offset just past the line ending
	number int    // 1-based
}

// splitLines keeps every offset and line ending, so a caller splices the original text instead of rebuilding it.
func splitLines(text string) []textLine {
	var lines []textLine
	start, number := 0, 1
	for i := 0; i < len(text); i++ {
		if text[i] != '\n' && text[i] != '\r' {
			continue
		}
		n := 1
		if text[i] == '\r' && i+1 < len(text) && text[i+1] == '\n' {
			n = 2
		}
		lines = append(lines, textLine{text[start:i], text[i : i+n], start, i + n, number})
		i += n - 1
		start = i + 1
		number++
	}
	if start < len(text) || len(text) == 0 {
		lines = append(lines, textLine{text[start:], "", start, len(text), number})
	}
	return lines
}

// detectEol is the dominant line ending of a text, used only for content this tool adds itself.
func detectEol(text string) string {
	crlf, lf := 0, 0
	for i := 0; i < len(text); i++ {
		if text[i] != '\n' {
			continue
		}
		if i > 0 && text[i-1] == '\r' {
			crlf++
		} else {
			lf++
		}
	}
	if crlf > lf {
		return "\r\n"
	}
	return "\n"
}

type splice struct {
	start, end  int
	replacement string
}

// applySplices applies non-overlapping splices; an overlap is a programming error and panics rather than corrupt a document.
func applySplices(text string, splices []splice) string {
	sorted := append([]splice(nil), splices...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].start != sorted[j].start {
			return sorted[i].start < sorted[j].start
		}
		return sorted[i].end < sorted[j].end
	})
	var out strings.Builder
	at := 0
	for i, s := range sorted {
		if i > 0 && s.start < sorted[i-1].end {
			panic(fmt.Sprintf("overlapping splices at %d-%d and %d-%d", sorted[i-1].start, sorted[i-1].end, s.start, s.end))
		}
		out.WriteString(text[at:s.start])
		out.WriteString(s.replacement)
		at = s.end
	}
	out.WriteString(text[at:])
	return out.String()
}

var lineTerminators = strings.NewReplacer("\r", "\n", "\xe2\x80\xa8", "\n", "\xe2\x80\xa9", "\n")

// multilineText gives every JavaScript line terminator the one Go's `(?m)` knows, which changes no offset a match reports.
func multilineText(text string) string { return lineTerminators.Replace(text) }

var (
	lastUpdateRe = regexp.MustCompile(`(?m)^\*\*Last update:\*\*` + jsSpace + `*(` + jsNotSpace + `*)` + jsSpace + `*$`)
	boldInfixRe  = regexp.MustCompile(`(?m)^\*\*Infix` + jsSpace + `*:\*\*` + jsSpace + `*(` + infix.Shape + `)` + jsSpace + `*$`)
)

func lastUpdateOf(text string) string {
	if m := lastUpdateRe.FindStringSubmatch(multilineText(text)); m != nil {
		return m[1]
	}
	return ""
}

// boldInfixOf is the infix of the `**Infix:** ABCDE` marker, under the infix rule, "" when the text carries none.
func boldInfixOf(text string) string {
	if m := boldInfixRe.FindStringSubmatch(multilineText(text)); m != nil && infix.Valid(m[1]) {
		return m[1]
	}
	return ""
}

func itoa(n int) string { return strconv.Itoa(n) }
