package bulker

import (
	"fmt"
	"strings"
)

const eol = "\n"

// fieldOrder is the canonical field order in the bulk: the source's own order is not reproduced, each line is, byte for byte,
// so a gathering is idempotent whatever order the source used. Resolution comes last: it is the one line the human writes.
var fieldOrder = []string{"Proposition", "Rationale", "Rloq", "Route", "Resolution"}

func orderedFields(e *entry) []*labelledLine {
	var ordered []*labelledLine
	hasResolution := false
	for _, label := range fieldOrder {
		for _, f := range e.fields {
			if f.label == label {
				ordered = append(ordered, f)
				hasResolution = hasResolution || label == "Resolution"
				break
			}
		}
	}
	// The bulk is where the human answers, so the line is always there to answer on.
	if !hasResolution {
		ordered = append(ordered, &labelledLine{label: "Resolution", sep: ":"})
	}
	return ordered
}

func renderEntry(e *entry) string {
	parts := []string{renderLine(e.headLine, eol)}
	for _, f := range orderedFields(e) {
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
			if isFilled(e.resolution) {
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
		fmt.Sprintf("%d filled %s ready for `bulker resolve`, %d pending.", filled, plural(filled, "Resolution", "Resolutions"), total-filled),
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

// renderBulk renders the bulk in the format of the `bulk` skill. Non-epic documents are grouped under `## Story <INFIX>` by the
// feature stem their file names share.
func renderBulk(epicInfix, epicSlug, lastUpdate string, docs []*bulkDoc) string {
	if epicInfix == "" {
		epicInfix = "UNKNOWN"
	}
	blocks := []string{
		"# Epic " + epicInfix,
		"**Last update:** " + lastUpdate + eol + "**Epic:** " + epicSlug,
		synthesise(docs),
	}
	group, grouped := "", false
	for _, doc := range docs {
		if doc.kind == kindEpic {
			blocks = append(blocks, renderDocSection(doc))
			continue
		}
		stem := groupOf(doc.sourcePath)
		if !grouped || stem != group {
			group, grouped = stem, true
			name := doc.infix
			if name == "" {
				name = strings.ToUpper(stem)
			}
			blocks = append(blocks, "## Story "+name)
		}
		blocks = append(blocks, renderDocSection(doc))
	}
	return strings.Join(blocks, eol+eol) + eol
}
