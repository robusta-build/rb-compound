package frontmatter

import (
	"regexp"
	"strings"
)

var markerKeys = map[string]string{
	"Dernière mise à jour": "lastUpdate",
	"Last update":          "lastUpdate",
	"Feature":              "feature",
	"Epic":                 "epic",
	"Infix":                "infix",
	"Version":              "version",
	"Module":               "module",
	"Owner":                "owner",
	"Grain":                "grain",
	"Depends on":           "dependsOn",
	"Sources":              "sources",
	"Status":               "status",
}

var (
	datePrefix = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}`)
	shaToken   = regexp.MustCompile(`^[0-9A-Za-z]+`)
)

// splitMarker reads `**<label>[ ]:** <value>` at the start of line; key is the frontmatter key of the label.
func splitMarker(kind DocKind, line string) (key, value string, ok bool) {
	line = strings.TrimRight(line, "\r\n")
	if !strings.HasPrefix(line, "**") {
		return "", "", false
	}
	end := strings.Index(line, ":**")
	if end < 0 {
		return "", "", false
	}
	label := line[2:end]
	label = strings.TrimSuffix(strings.TrimSuffix(label, " "), " ")
	if strings.HasSuffix(line[2:end], " ") && strings.HasSuffix(label, " ") {
		return "", "", false
	}
	if label == "Date" && kind == "brainstorm" {
		key = "lastUpdate"
	} else if k, found := markerKeys[label]; found {
		key = k
	} else {
		return "", "", false
	}
	return key, strings.TrimSpace(line[end+3:]), true
}

// ReadMarker reads one header-zone line; false when the line stays body text.
func ReadMarker(kind DocKind, line string) (meta Meta, note string, ok bool) {
	key, value, ok := splitMarker(kind, line)
	if !ok {
		return nil, "", false
	}
	switch {
	case value == "":
		return nil, "", true
	case key == "status":
		meta, note = readStatus(kind, value)
		return meta, note, true
	}
	return Meta{{Key: key, Value: value}}, "", true
}

func readStatus(kind DocKind, value string) (Meta, string) {
	word := value
	if i := strings.IndexAny(value, " \t("); i >= 0 {
		word = value[:i]
	}
	meta := Meta{{Key: "status", Value: word}}
	rest := strings.TrimSpace(value[len(word):])
	if rest == "" {
		return meta, ""
	}
	inside, after := "", ""
	if strings.HasPrefix(rest, "(") {
		inside, after = splitParenthesis(rest)
	} else {
		after = rest
	}
	leftover := inside
	if inside != "" {
		meta, leftover = readCanonical(kind, word, meta, inside)
	}
	return meta, joinNote(leftover, after)
}

// splitParenthesis cuts the leading parenthesis of s at its matching close; the whole text follows an unbalanced one.
func splitParenthesis(s string) (inside, after string) {
	depth := 0
	for i, c := range s {
		switch c {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return s[1:i], s[i+1:]
			}
		}
	}
	return s[1:], ""
}

// readCanonical takes the date, commit and branch the status carries; leftover is the rest of the parenthesis.
func readCanonical(kind DocKind, word string, meta Meta, inside string) (Meta, string) {
	date := datePrefix.FindString(inside)
	if date == "" || KeyPresence(kind, "statusDate", word) == Unknown {
		return meta, inside
	}
	meta = append(meta, Entry{Key: "statusDate", Value: date})
	rest := inside[len(date):]
	after, found := strings.CutPrefix(rest, ", commit ")
	if !found || KeyPresence(kind, "commit", word) == Unknown {
		return meta, rest
	}
	sha := shaToken.FindString(after)
	if !commitPattern.MatchString(sha) {
		return meta, rest
	}
	meta = append(meta, Entry{Key: "commit", Value: sha})
	rest = after[len(sha):]
	if KeyPresence(kind, "branch", word) == Unknown {
		return meta, rest
	}
	for _, sep := range []string{" on ", " sur "} {
		if tail, found := strings.CutPrefix(rest, sep); found {
			branch := strings.FieldsFunc(tail, func(r rune) bool { return r == ' ' || r == ',' || r == '\t' })
			if len(branch) > 0 {
				meta = append(meta, Entry{Key: "branch", Value: branch[0]})
				return meta, tail[strings.Index(tail, branch[0])+len(branch[0]):]
			}
		}
	}
	return meta, rest
}

func joinNote(parts ...string) string {
	var kept []string
	for _, p := range parts {
		p = strings.TrimLeft(p, ",—- \t ")
		if p = strings.TrimSpace(p); p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, " ")
}
