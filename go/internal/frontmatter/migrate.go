package frontmatter

import (
	"sort"
	"strings"
)

type Finding struct {
	File     string   `json:"file"`
	Line     int      `json:"line"`
	Severity Severity `json:"severity"`
	Reason   Reason   `json:"reason"`
	Key      string   `json:"key,omitempty"`
}

type Conflict struct {
	Line        int
	Key         string
	Frontmatter string
	Marker      string
}

type MarkerLine struct {
	Line int
	Key  string
}

// Migration is the outcome of one document text.
type Migration struct {
	Text      string
	Changed   bool
	Conflicts []Conflict
	Repeated  []MarkerLine
	Repairs   []Repair
}

type bodyLine struct {
	text, ending string
	number       int
}

// headerZone splits body into lines and returns those before the first `## ` line.
func headerZone(body string, firstNumber int) (lines []bodyLine) {
	number := firstNumber
	for body != "" {
		line, rest, ending := cutLine(body)
		if strings.HasPrefix(line, "## ") {
			break
		}
		lines = append(lines, bodyLine{line, ending, number})
		body, number = rest, number+1
	}
	return lines
}

// Migrate moves the header-zone markers of text into its frontmatter and, on a document it changes, sets rbc to version; err is a *LineError.
func Migrate(kind DocKind, text, version string) (Migration, error) {
	unchanged := Migration{Text: text}
	doc, repairs, err := Parse(text)
	if err != nil {
		return unchanged, err
	}
	original := doc.Body
	zone := headerZone(original, bodyStartLine(text, original))
	plan := planMarkers(kind, doc.Meta, zone)
	if len(plan.conflicts) > 0 {
		unchanged.Conflicts = plan.conflicts
		return unchanged, nil
	}
	if len(plan.removed) == 0 {
		return unchanged, nil
	}
	for _, e := range plan.added {
		doc.Meta = doc.Meta.Set(e.Key, e.Value)
	}
	doc.Meta = doc.Meta.Set("rbc", version)
	if doc.eol == "" {
		_, _, doc.eol = cutLine(original)
		if doc.eol == "" {
			doc.eol = "\n"
		}
	}
	doc.Body = rewriteBody(original, zone, plan.removed)
	out, err := Stringify(doc)
	if err != nil {
		return unchanged, err
	}
	return Migration{Text: out, Changed: true, Repeated: plan.repeated, Repairs: repairs}, nil
}

type markerPlan struct {
	added     Meta
	removed   map[int]string // header-zone index to its replacement line, "" for a plain removal
	repeated  []MarkerLine
	conflicts []Conflict
}

func planMarkers(kind DocKind, block Meta, zone []bodyLine) markerPlan {
	plan := markerPlan{removed: map[int]string{}}
	read := map[string]bool{}
	for i, l := range zone {
		meta, note, ok := ReadMarker(kind, l.text)
		if !ok {
			continue
		}
		if len(meta) > 0 && read[meta[0].Key] {
			plan.repeated = append(plan.repeated, MarkerLine{Line: l.number, Key: meta[0].Key})
			continue
		}
		for _, e := range meta {
			read[e.Key] = true
			existing, has := block.Get(e.Key)
			switch {
			case !has:
				plan.added = append(plan.added, e)
			case existing != e.Value:
				plan.conflicts = append(plan.conflicts, Conflict{Line: l.number, Key: e.Key, Frontmatter: existing, Marker: e.Value})
			}
		}
		plan.removed[i] = ""
		if note != "" {
			plan.removed[i] = "Status note: " + note + l.ending
		}
	}
	return plan
}

func rewriteBody(body string, zone []bodyLine, removed map[int]string) string {
	var b strings.Builder
	consumed := 0
	for i, l := range zone {
		consumed += len(l.text) + len(l.ending)
		if replacement, ok := removed[i]; ok {
			b.WriteString(replacement)
			continue
		}
		b.WriteString(l.text + l.ending)
	}
	b.WriteString(body[consumed:])
	return b.String()
}

// bodyStartLine is the file line of the first body byte; the BOM counts for nothing.
func bodyStartLine(text, body string) int {
	return strings.Count(text[:len(text)-len(body)], "\n") + 1
}

// Check returns the findings of one document text, in line order; it never fails.
func Check(kind DocKind, file, text string) []Finding {
	finding := func(line int, reason Reason, key string) Finding {
		return Finding{File: file, Line: line, Severity: reason.Severity(), Reason: reason, Key: key}
	}
	doc, repairs, err := Parse(text)
	if err != nil {
		le := err.(*LineError)
		return []Finding{finding(le.Line, le.Reason, "")}
	}
	if first, _, _ := cutLine(strings.TrimPrefix(text, bomMark)); first != "---" {
		return []Finding{finding(1, NoFrontmatter, "")}
	}
	var out []Finding
	for _, r := range repairs {
		out = append(out, finding(r.Line, RepairedLine, ""))
	}
	status, _ := doc.Meta.Get("status")
	lineOf := blockLines(text)
	for _, e := range doc.Meta {
		line := lineOf[e.Key]
		if KeyPresence(kind, e.Key, status) == Unknown {
			out = append(out, finding(line, UnknownKey, e.Key))
		} else if reason, ok := Validate(kind, e.Key, e.Value); !ok {
			out = append(out, finding(line, reason, e.Key))
		}
	}
	for _, key := range requiredKeys[kind] {
		if _, has := doc.Meta.Get(key); !has {
			out = append(out, finding(1, MissingKey, key))
		}
	}
	for _, l := range headerZone(doc.Body, bodyStartLine(strings.TrimPrefix(text, bomMark), doc.Body)) {
		if key, _, ok := splitMarker(kind, l.text); ok {
			out = append(out, finding(l.number, BoldMarker, key))
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Line < out[j].Line })
	return out
}

// blockLines maps each key to the file line of its first line holding a value.
func blockLines(text string) map[string]int {
	lines := map[string]int{}
	rest := strings.TrimPrefix(text, bomMark)
	_, rest, _ = cutLine(rest)
	for n := 2; rest != ""; n++ {
		line, after, _ := cutLine(rest)
		rest = after
		if line == "---" {
			break
		}
		colon := strings.IndexByte(line, ':')
		if colon < 0 || isCommentLine(line) {
			continue
		}
		key := strings.TrimRight(line[:colon], " \t")
		if _, seen := lines[key]; !seen && validKey(key) && strings.TrimSpace(line[colon+1:]) != "" {
			lines[key] = n
		}
	}
	return lines
}
