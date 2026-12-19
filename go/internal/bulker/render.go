package bulker

import (
	"fmt"
	"strings"
)

const eol = "\n"

// fieldOrder is the canonical field order in the bulk: the source's own order is not reproduced, each line is, byte for byte,
// so a gathering is idempotent whatever order the source used. Answer comes last: it is the one line the human writes.
var fieldOrder = []string{"Proposition", "Rationale", "Rloq", "Route", "Answer"}

func orderedFields(e *entry) []*labelledLine {
	var ordered []*labelledLine
	hasAnswer := false
	for _, label := range fieldOrder {
		for _, f := range e.fields {
			if f.label == label {
				ordered = append(ordered, f)
				hasAnswer = hasAnswer || label == "Answer"
				break
			}
		}
	}
	// The bulk is where the human answers, so the line is always there to answer on.
	if !hasAnswer {
		ordered = append(ordered, &labelledLine{label: "Answer", sep: ":"})
	}
	return ordered
}

// renderEntry gives the `- Yaml:` line, when the entry has an rbc or unknown keys, just before its Answer line, always the last.
func renderEntry(e *entry) string {
	parts := []string{renderLine(e.headLine, eol)}
	for _, f := range orderedFields(e) {
		if f.label == "Answer" && len(e.extras) > 0 {
			parts = append(parts, "- Yaml: "+flowLine(e.extras.firstly("rbc")))
		}
		parts = append(parts, renderLine(f, eol))
	}
	return strings.Join(parts, eol)
}

func renderDocSection(doc *bulkDoc) string {
	blocks := []string{"### " + bulkHeadingFor(doc.kind) + " (" + doc.sourcePath + ")"}
	var gaps, questions []*entry
	for _, e := range doc.entries {
		if entryTypeOf(e.headLine.label) == "gap" {
			gaps = append(gaps, e)
		} else {
			questions = append(questions, e)
		}
	}
	if len(gaps) > 0 {
		blocks = append(blocks, "Gaps:")
		for _, e := range gaps {
			blocks = append(blocks, renderEntry(e))
		}
	}
	if len(questions) > 0 {
		blocks = append(blocks, "Open Questions:")
		for _, e := range questions {
			blocks = append(blocks, renderEntry(e))
		}
	}
	return strings.Join(blocks, eol+eol)
}

func plural(count int, one, many string) string {
	if count == 1 {
		return one
	}
	return many
}

// synthesise is the deterministic worklist: counts only, never a second epic summary.
func synthesise(docs []*bulkDoc) string {
	total, gaps, filled, keyless := 0, 0, 0, 0
	for _, doc := range docs {
		for _, e := range doc.entries {
			total++
			if entryTypeOf(e.headLine.label) == "gap" {
				gaps++
			}
			if isFilled(e.answer) {
				filled++
			}
			if e.key == nil {
				keyless++
			}
		}
	}
	lines := []string{
		fmt.Sprintf("%d %s across %d %s: %d %s, %d open %s.", total, plural(total, "entry", "entries"), len(docs), plural(len(docs), "document", "documents"),
			gaps, plural(gaps, "gap", "gaps"), total-gaps, plural(total-gaps, "question", "questions")),
		fmt.Sprintf("%d filled %s ready for `bulker resolve`, %d pending.", filled, plural(filled, "Answer", "Answers"), total-filled),
	}
	if keyless > 0 {
		lines = append(lines, fmt.Sprintf("%d %s carry no key — key them in their source before `bulker resolve`.", keyless, plural(keyless, "entry", "entries")))
	}
	return strings.Join(lines, eol)
}

// groupOf is `features/x/better-bulkman.design.md` → `features/x/better-bulkman`: the stem a story and its design share.
func groupOf(sourcePath string) string {
	normalised := strings.ReplaceAll(sourcePath, `\`, "/")
	dir := ""
	if strings.Contains(normalised, "/") {
		dir = normalised[:strings.LastIndex(normalised, "/")+1]
	}
	return dir + stemSuffixRe.ReplaceAllString(normalised[len(dir):], "")
}

// renderBulk renders the Markdown form in the format of the `bulk` skill. Non-epic documents are grouped under `## Story <INFIX>`
// by the feature stem their file names share; extras, the keys bulker does not rebuild from the epic, give the `**Yaml:**` line.
func renderBulk(epicInfix, epicSlug, lastUpdate string, extras yamlFields, docs []*bulkDoc) string {
	if epicInfix == "" {
		epicInfix = "UNKNOWN"
	}
	header := "**Last update:** " + lastUpdate + eol + "**Epic:** " + epicSlug
	if kept := extras.without(rebuiltKeys...); len(kept) > 0 {
		header += eol + "**Yaml:** " + flowLine(kept.firstly("project", "module"))
	}
	blocks := []string{"# Epic " + epicInfix, header, synthesise(docs)}
	group, grouped := "", false
	for _, doc := range docs {
		if doc.kind == kindEpic {
			blocks = append(blocks, renderDocSection(doc))
			continue
		}
		stem := groupOf(doc.sourcePath)
		if !grouped || stem != group {
			group, grouped = stem, true
			name := doc.storyName
			if name == "" {
				name = doc.infix
			}
			if name == "" {
				name = strings.ToUpper(stem)
			}
			blocks = append(blocks, "## Story "+name)
		}
		blocks = append(blocks, renderDocSection(doc))
	}
	return strings.Join(blocks, eol+eol) + eol
}
