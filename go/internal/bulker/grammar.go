package bulker

import (
	"regexp"
	"strings"

	"github.com/robusta-build/rb-compound/go/internal/infix"
)

// The entry grammar, one line at a time:
//
//	entry-head := "- " (key | legacy) sep text
//	key        := ("Gap" | "OQ") "-" infix "-" number
//	legacy     := ("Gap" | "Open Question") " " number
//	field-line := "- " label sep [text]
//
// sep is ":" or " :", whichever the source wrote, so a line renders back byte for byte.

const (
	keySource    = `(?:Gap|OQ)-` + infix.Shape + `-[1-9][0-9]*`
	legacySource = `(?:Gap|Open Question) [1-9][0-9]*`
)

var (
	headRe  = regexp.MustCompile(`^- (` + keySource + `|` + legacySource + `)( ?:)(` + notEOL + `*)$`)
	fieldRe = regexp.MustCompile(`^- (Proposition|Rationale|Answer|Route|Rloq|Note)( ?:)(` + notEOL + `*)$`)
	// bulkFieldRe adds the `- Yaml:` line, read in the bulk only.
	bulkFieldRe = regexp.MustCompile(`^- (Proposition|Rationale|Answer|Route|Rloq|Note|Yaml)( ?:)(` + notEOL + `*)$`)
	unknownRe   = regexp.MustCompile(`^- ([A-Za-z][A-Za-z0-9 ]{0,29}?)( ?:)(` + notEOL + `*)$`)
	keyRe       = regexp.MustCompile(`^` + keySource + `$`)
)

// labelledLine is a head or field line split so it renders back byte for byte.
type labelledLine struct {
	label string
	sep   string // ":" or " :" as written
	text  string // rest of the line after the separator, verbatim
	// continuations are the following lines, verbatim and without their line endings
	continuations []string
	line          int     // 1-based, 0 when the line was not read from a file
	yaml          *string // the YAML text the line was built from, nil when read from Markdown
}

type entryKey struct {
	infix string
	text  string // `Gap-BULKER-1`, exactly as written
}

func parseLine(re *regexp.Regexp, line string) *labelledLine {
	m := re.FindStringSubmatch(line)
	if m == nil {
		return nil
	}
	return &labelledLine{label: m[1], sep: m[2], text: m[3]}
}

// parseHeadLine is an entry head line, keyed or legacy.
func parseHeadLine(line string) *labelledLine {
	head := parseLine(headRe, line)
	if head != nil && isKeyLabel(head.label) && parseKey(head.label) == nil {
		return nil
	}
	return head
}

func isKeyLabel(label string) bool {
	return strings.HasPrefix(label, "Gap-") || strings.HasPrefix(label, "OQ-")
}

// parseFieldLine is a recognised field line; `Note` is legacy noise.
func parseFieldLine(line string) *labelledLine { return parseLine(fieldRe, line) }

// parseBulkFieldLine is a field line of the bulk, `- Yaml:` included.
func parseBulkFieldLine(line string) *labelledLine { return parseLine(bulkFieldRe, line) }

// parseUnknownFieldLine is a `- Word:` line the grammar does not model: the document must be refused.
func parseUnknownFieldLine(line string) *labelledLine { return parseLine(unknownRe, line) }

// parseKey reads `Gap-BULKER-1`; a legacy `Gap 1` label carries no key.
func parseKey(label string) *entryKey {
	if !keyRe.MatchString(label) {
		return nil
	}
	parts := strings.Split(label, "-")
	if !infix.Valid(parts[1]) {
		return nil
	}
	return &entryKey{infix: parts[1], text: label}
}

// entryTypeOf is "gap" or "oq", readable from a keyed head as well as a legacy one.
func entryTypeOf(label string) string {
	if strings.HasPrefix(label, "Gap") {
		return "gap"
	}
	return "oq"
}

// renderLine gives a head or field line back in its exact source form.
func renderLine(l *labelledLine, eol string) string {
	head := "- " + l.label + l.sep + l.text
	return strings.Join(append([]string{head}, l.continuations...), eol)
}

// markdownValue is the text after the separator minus one leading space, then the continuation lines, joined by LF.
func markdownValue(l *labelledLine) string {
	return strings.Join(append([]string{strings.TrimPrefix(l.text, " ")}, l.continuations...), "\n")
}

// yamlValue is the text the YAML form carries: the YAML text the line was built from, else its Markdown value.
func yamlValue(l *labelledLine) string {
	if l.yaml != nil {
		return *l.yaml
	}
	return markdownValue(l)
}

// lineOfYAML is the Markdown line a YAML text gives: `- <label>:`, one space and its first line when not empty, then its other lines;
// its trailing line breaks are dropped.
func lineOfYAML(label, value string) *labelledLine {
	lines := strings.Split(strings.TrimRight(value, "\n"), "\n")
	l := &labelledLine{label: label, sep: ":", continuations: lines[1:], yaml: &value}
	if lines[0] != "" {
		l.text = " " + lines[0]
	}
	return l
}
