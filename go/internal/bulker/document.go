package bulker

import (
	"fmt"

	"github.com/robusta-build/rb-compound/go/internal/frontmatter"
	"github.com/robusta-build/rb-compound/go/internal/infix"
	"github.com/robusta-build/rb-compound/go/internal/rbcversion"
)

// frontmatterOf reads the metadata only: Parse runs on the whole text, its repairs are ignored, a refusal or an infix outside
// the grammar is one warning and the body is read instead. rbc is the version key, "" when absent.
func frontmatterOf(text, path string) (found, rbc string, warnings []string) {
	doc, _, err := frontmatter.Parse(text)
	if err != nil {
		if le, ok := err.(*frontmatter.LineError); ok {
			return "", "", []string{fmt.Sprintf("%s: frontmatter unreadable, line %d: %s — infix read from the body", path, le.Line, le.Reason)}
		}
		return "", "", []string{fmt.Sprintf("%s: frontmatter unreadable — infix read from the body", path)}
	}
	rbc, _ = doc.Meta.Get(rbcversion.Key)
	value, ok := doc.Meta.Get("infix")
	if !ok {
		return "", rbc, nil
	}
	if !infix.Valid(value) {
		return "", rbc, []string{fmt.Sprintf("%s: frontmatter infix %q breaks the infix rule: %s — infix read from the body", path, value, infix.Rule)}
	}
	return value, rbc, nil
}

// infixOf: the frontmatter, then the bold marker, then the infix of the first keyed entry, then none.
func infixOf(text, path string, section *docSection) (found, rbc string, warnings []string) {
	found, rbc, warnings = frontmatterOf(text, path)
	if found == "" {
		found = boldInfixOf(text)
	}
	if found == "" {
		found = firstKeyInfix(section)
	}
	return found, rbc, warnings
}

func firstKeyInfix(section *docSection) string {
	if section != nil {
		for _, e := range section.entries {
			if e.key != nil {
				return e.key.infix
			}
		}
	}
	return ""
}

// parseDocument parses a Compound source document: everything outside `## Open Questions & Gaps` stays opaque bytes, offsets
// included, so a caller splices rather than rebuilds. A document either parses whole or fails whole.
func parseDocument(text, path string) (*sourceDoc, *ParseError) {
	kind := docKindOf(path)
	if kind == "" {
		kind = kindDesign
	}
	lines := splitLines(text)
	canonical, legacy := scanHeadings(lines)
	if len(canonical) > 1 {
		return nil, &ParseError{path, canonical[1].number, "two `## " + canonicalHeading + "` sections in one file"}
	}

	var section *docSection
	if len(canonical) == 1 {
		heading := canonical[0]
		s := sectionSpan(lines, heading)
		entries, perr := parseEntries(bodyLines(lines, heading, s), path, parseFieldLine)
		if perr != nil {
			return nil, perr
		}
		section = &docSection{span: s, entries: entries}
	}

	infix, rbc, warnings := infixOf(text, path, section)
	if len(legacy) > 0 {
		warnings = append(warnings, path+": legacy heading `"+trimJS(legacy[0].text)+"` is not a section — no entry read from this file")
	}
	return &sourceDoc{path: path, kind: kind, infix: infix, rbc: rbc, text: text, section: section, warnings: warnings}, nil
}
