package bulker

import (
	"os"
	"strings"

	"github.com/robusta-build/rb-compound/go/internal/frontmatter"
)

// epicHeader is what the YAML form takes from the epic at each write; "" is an absent field.
type epicHeader struct {
	epic             string
	infix            string
	title            string
	featureStatement string
	context          string
}

var (
	statementTitles = []string{"Feature Statement", "Epic"}
	contextTitles   = []string{"Context", "Contexte & architecture cible", "Context & target architecture"}
)

// epicHeaderOf reads the epic of t, never its frontmatter beyond `epic` and `infix`; a folder with no epic gives the infix of its
// story alone.
func (r runner) epicHeaderOf(t target) epicHeader {
	if t.epicPath == "" {
		story := r.env.join(t.dir, t.slug+".story.md")
		data, err := os.ReadFile(story)
		if err != nil {
			return epicHeader{}
		}
		return epicHeader{infix: documentInfix(string(data), story)}
	}
	data, err := os.ReadFile(t.epicPath)
	if err != nil {
		return epicHeader{}
	}
	text := string(data)
	header := epicHeader{epic: strings.TrimSuffix(r.env.basename(t.epicPath), epicSuffix), infix: documentInfix(text, t.epicPath)}
	body := text
	if doc, _, err := frontmatter.Parse(text); err == nil {
		body = doc.Body
		if slug, ok := doc.Meta.Get("epic"); ok && slug != "" {
			header.epic = slug
		}
	}
	lines := outsideFences(splitLines(body))
	header.title = titleOf(lines)
	header.featureStatement = sectionBody(lines, statementTitles)
	header.context = sectionBody(lines, contextTitles)
	return header
}

// documentInfix is the infix a source document gives: frontmatter, bold marker, first key.
func documentInfix(text, path string) string {
	if doc, perr := parseDocument(text, path); perr == nil {
		return doc.infix
	}
	found, _, _ := frontmatterOf(text, path)
	if found == "" {
		found = boldInfixOf(text)
	}
	return found
}

type bodyLine struct {
	text    string
	heading int // the heading level, 0 for any other line and for a line inside a fenced block
}

func outsideFences(lines []textLine) []bodyLine {
	var out []bodyLine
	fence := ""
	for _, line := range lines {
		trimmed := strings.TrimLeft(line.text, " ")
		marker := ""
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			marker = trimmed[:3]
		}
		level := 0
		switch {
		case fence != "":
			if marker == fence {
				fence = ""
			}
		case marker != "":
			fence = marker
		default:
			level = headingLevel(line.text)
		}
		out = append(out, bodyLine{line.text, level})
	}
	return out
}

// titleOf is the first level-1 heading: the text after `Epic :` or `Epic:`, else the whole text; `# Epic` alone gives none.
func titleOf(lines []bodyLine) string {
	for _, line := range lines {
		if line.heading != 1 {
			continue
		}
		text := trimJS(line.text[2:])
		for _, prefix := range []string{"Epic :", "Epic:"} {
			if strings.HasPrefix(text, prefix) {
				return trimJS(text[len(prefix):])
			}
		}
		if text == "Epic" {
			return ""
		}
		return text
	}
	return ""
}

// sectionBody is the body of the first section titled in titles, in their order of preference, its blank edges dropped.
func sectionBody(lines []bodyLine, titles []string) string {
	for _, title := range titles {
		for i, line := range lines {
			if line.heading != 2 || trimJS(line.text[3:]) != title {
				continue
			}
			var body []string
			for _, next := range lines[i+1:] {
				if next.heading == 1 || next.heading == 2 {
					break
				}
				body = append(body, next.text)
			}
			for len(body) > 0 && trimJS(body[0]) == "" {
				body = body[1:]
			}
			for len(body) > 0 && trimJS(body[len(body)-1]) == "" {
				body = body[:len(body)-1]
			}
			return strings.Join(body, "\n")
		}
	}
	return ""
}
