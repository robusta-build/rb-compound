// Package frontmatter — reads and writes the YAML frontmatter of a document text, never a file.
//
// Design: features/frontmatter/frontmatter-parser/frontmatter-parser.design.md
// Requirements: R-FRONTPARSER-01, R-FRONTPARSER-02, R-FRONTPARSER-03, R-FRONTPARSER-04, R-FRONTPARSER-05, R-FRONTPARSER-06, R-FRONTPARSER-07, R-FRONTPARSER-08, R-FRONTPARSER-21, R-FRONTPARSER-22, R-FRONTPARSER-23, R-FRONTPARSER-24, R-FRONTPARSER-25, R-FRONTPARSER-26, R-FRONTPARSER-41, R-FRONTPARSER-42, R-FRONTPARSER-43, R-FRONTPARSER-44, R-FRONTPARSER-45, R-FRONTPARSER-61, R-FRONTPARSER-62, R-FRONTPARSER-63, R-FRONTPARSER-83
//
// Design: features/agent-iteration/drop-roadmap-prepare/drop-roadmap-prepare.design.md
// Requirements: R-DROPROADMAP-41, R-DROPROADMAP-42, R-DROPROADMAP-43, R-DROPROADMAP-44
//
// Design: features/frontmatter/__done/frontmatter-schema/frontmatter-schema.design.md
// Requirements: R-FRONTSCHEMA-01, R-FRONTSCHEMA-02, R-FRONTSCHEMA-03, R-FRONTSCHEMA-21, R-FRONTSCHEMA-22, R-FRONTSCHEMA-41, R-FRONTSCHEMA-42, R-FRONTSCHEMA-43, R-FRONTSCHEMA-61
//
// Design: features/frontmatter/__done/frontmatter-migrate/frontmatter-migrate.design.md
// Requirements: R-FRONTMIGRATE-01, R-FRONTMIGRATE-02, R-FRONTMIGRATE-03, R-FRONTMIGRATE-04, R-FRONTMIGRATE-05, R-FRONTMIGRATE-21, R-FRONTMIGRATE-22, R-FRONTMIGRATE-23, R-FRONTMIGRATE-24, R-FRONTMIGRATE-25, R-FRONTMIGRATE-26, R-FRONTMIGRATE-27, R-FRONTMIGRATE-41, R-FRONTMIGRATE-42
//
// Design: features/harness/__done/reintegration-steps/reintegration-steps.design.md
// Requirements: R-REINTEGRATION-21, R-REINTEGRATION-22, R-REINTEGRATION-23, R-REINTEGRATION-24
//
// Design: features/agent-iteration/drop-batches/drop-batches.design.md
// Requirements: R-DROPBATCHES-41, R-DROPBATCHES-42
//
// Design: features/agent-iteration-2/__done/resolved-key/resolved-key.design.md
// Requirements: R-RESOLVEDKEY-01, R-RESOLVEDKEY-02, R-RESOLVEDKEY-03, R-RESOLVEDKEY-04, R-RESOLVEDKEY-05
//
// Design: features/agent-iteration-3/ticket-key/ticket-key.design.md
// Requirements: R-TICKETKEY-01, R-TICKETKEY-02, R-TICKETKEY-03, R-TICKETKEY-04
//
// Design: features/agent-iteration-3/version-key/version-key.design.md
// Requirements: R-VERSIONKEY-41, R-VERSIONKEY-42, R-VERSIONKEY-43
//
// Design: features/agent-iteration-3/__done/epic-done/epic-done.design.md
// Requirements: R-EPICDONE-01, R-EPICDONE-02, R-EPICDONE-03
package frontmatter

import (
	"fmt"
	"slices"
	"strings"
)

// Entry is one key of the block. Value is the text of the scalar as written, unquoted.
type Entry struct {
	Key   string
	Value string
	Raw   string // source line of an unknown key read without repair, written back as is; "" otherwise
}

// Meta is an ordered list of entries, one per key, in read order.
type Meta []Entry

// Document is a text split around its frontmatter.
type Document struct {
	Meta Meta
	Body string // every byte after the closing `---` line, unchanged

	bom        bool
	eol        string
	closeNoEOL bool
}

type RepairKind string

const (
	Repaired    RepairKind = "repaired"
	Comment     RepairKind = "comment"
	RepeatedKey RepairKind = "repeated-key"
	Blank       RepairKind = "blank"
	EmptyValue  RepairKind = "empty-value"
)

// Repair is a block line the read repaired or dropped.
type Repair struct {
	Line int // 1-based in the file, the opening `---` is line 1, the BOM counts for nothing
	Text string
	Kind RepairKind
}

type Reason string

const (
	UnclosedBlock   Reason = "unclosed-block"
	NotKeyValue     Reason = "not-key-value"
	StructuredValue Reason = "structured-value"
	UnsupportedYAML Reason = "unsupported-yaml"
)

// LineError is the only error of Parse.
type LineError struct {
	Line   int
	Text   string
	Reason Reason
}

func (e *LineError) Error() string {
	return fmt.Sprintf("line %d: %s: %s", e.Line, e.Reason, e.Text)
}

const bomMark = "\uFEFF"

var keys = []string{"rbc", "feature", "epic", "infix", "ticket", "status", "statusDate", "commit", "branch", "resolved", "version", "dependsOn", "owner", "sources"}

var legacyNames = map[string][]string{"resolved": {"reintegration"}}

// Keys returns the 14 known keys in writing order.
func Keys() []string { return append([]string(nil), keys...) }

// Aliases gives the key, then its legacy names; [key] for any other key.
func Aliases(key string) []string { return append([]string{key}, legacyNames[key]...) }

func isKnown(key string) bool {
	for _, k := range keys {
		if slices.Contains(Aliases(k), key) {
			return true
		}
	}
	return false
}

// canonical gives the key a legacy name stands for; any other key is its own.
func canonical(key string) string {
	for current, legacy := range legacyNames {
		if slices.Contains(legacy, key) {
			return current
		}
	}
	return key
}

// Lookup gives the value of key, else of its first legacy name present.
func (m Meta) Lookup(key string) (string, bool) {
	for _, name := range Aliases(key) {
		if v, ok := m.Get(name); ok {
			return v, true
		}
	}
	return "", false
}

// Get returns the value of key; false when absent.
func (m Meta) Get(key string) (string, bool) {
	for _, e := range m {
		if e.Key == key {
			return e.Value, true
		}
	}
	return "", false
}

// Set replaces the value in place and clears Raw, or appends; an empty value deletes. Used like append.
func (m Meta) Set(key, value string) Meta {
	if value == "" {
		return m.Delete(key)
	}
	for i := range m {
		if m[i].Key == key {
			m[i].Value, m[i].Raw = value, ""
			return m
		}
	}
	return append(m, Entry{Key: key, Value: value})
}

// Delete removes the given keys. Used like append.
func (m Meta) Delete(drop ...string) Meta {
	kept := m[:0]
	for _, e := range m {
		if !slices.Contains(drop, e.Key) {
			kept = append(kept, e)
		}
	}
	return kept
}

// Parse never writes, never opens a file; err is a *LineError.
func Parse(text string) (doc Document, repairs []Repair, err error) {
	if strings.HasPrefix(text, bomMark) {
		doc.bom = true
		text = text[len(bomMark):]
	}
	opening, rest, eol := cutLine(text)
	if opening != "---" {
		doc.Body = text
		return doc, nil, nil
	}
	if eol == "" {
		return Document{}, nil, &LineError{Line: 1, Text: opening, Reason: UnclosedBlock}
	}
	var block []string
	for {
		if rest == "" {
			return Document{}, nil, &LineError{Line: 1, Text: opening, Reason: UnclosedBlock}
		}
		line, after, ending := cutLine(rest)
		rest = after
		if line == "---" {
			doc.closeNoEOL = ending == ""
			break
		}
		block = append(block, line)
	}
	doc.eol, doc.Body = eol, rest
	r := newReader(block)
	if lerr := r.read(); lerr != nil {
		return Document{}, nil, lerr
	}
	doc.Meta = r.meta
	return doc, r.repairs, nil
}

// cutLine splits the first line of s from the rest; ending is "\n", "\r\n" or "" at the end of s.
func cutLine(s string) (line, rest, ending string) {
	i := strings.IndexByte(s, '\n')
	if i < 0 {
		return s, "", ""
	}
	if i > 0 && s[i-1] == '\r' {
		return s[:i-1], s[i+1:], "\r\n"
	}
	return s[:i], s[i+1:], "\n"
}
