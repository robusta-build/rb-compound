package frontmatter

import (
	"errors"
	"fmt"
	"strings"
)

var alwaysQuoted = map[string]bool{"statusDate": true, "commit": true, "branch": true, "resolved": true, "sources": true}

// Stringify fails on a Meta it cannot write as one block: a key outside the key grammar,
// a repeated key, a value holding a line break.
func Stringify(doc Document) (string, error) {
	if err := validate(doc.Meta); err != nil {
		return "", err
	}
	var b strings.Builder
	if doc.bom {
		b.WriteString(bomMark)
	}
	lines := orderedLines(doc.Meta)
	if len(lines) == 0 {
		b.WriteString(doc.Body)
		return b.String(), nil
	}
	eol := doc.eol
	if eol == "" {
		eol = firstEOL(doc.Body)
	}
	b.WriteString("---" + eol)
	for _, l := range lines {
		b.WriteString(l + eol)
	}
	b.WriteString("---")
	if !(doc.closeNoEOL && doc.Body == "") {
		b.WriteString(eol)
	}
	b.WriteString(doc.Body)
	return b.String(), nil
}

func validate(m Meta) error {
	seen := map[string]bool{}
	for _, e := range m {
		switch {
		case !validKey(e.Key):
			return fmt.Errorf("key %q is outside the key grammar", e.Key)
		case seen[e.Key]:
			return fmt.Errorf("key %q is repeated", e.Key)
		case strings.ContainsAny(e.Value, "\r\n") || strings.ContainsAny(e.Raw, "\r\n"):
			return errors.New("value of " + e.Key + " holds a line break")
		}
		seen[e.Key] = true
	}
	return nil
}

func orderedLines(m Meta) []string {
	var lines []string
	for _, k := range keys {
		for _, name := range Aliases(k) {
			for _, e := range m {
				if e.Key == name {
					lines = appendLine(lines, e)
				}
			}
		}
	}
	for _, e := range m {
		if !isKnown(e.Key) {
			lines = appendLine(lines, e)
		}
	}
	return lines
}

func appendLine(lines []string, e Entry) []string {
	switch {
	case e.Raw != "":
		return append(lines, e.Raw)
	case e.Value == "":
		return lines
	}
	return append(lines, e.Key+": "+formatValue(e.Key, e.Value))
}

func formatValue(key, v string) string {
	if alwaysQuoted[canonical(key)] || needsQuotes(v) {
		return "'" + strings.ReplaceAll(v, "'", "''") + "'"
	}
	return v
}

func needsQuotes(v string) bool {
	return strings.ContainsRune("-?:,[]{}#&*!|>'\"%@`", rune(v[0])) ||
		strings.Contains(v, ": ") || strings.Contains(v, " #") ||
		strings.HasSuffix(v, ":") || v[0] == ' ' || v[len(v)-1] == ' '
}

func firstEOL(body string) string {
	_, _, ending := cutLine(body)
	if ending == "" {
		return "\n"
	}
	return ending
}
