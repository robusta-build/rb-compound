package bulker

import (
	"regexp"
	"strings"
)

type docKind string

const (
	kindEpic       docKind = "epic"
	kindStory      docKind = "story"
	kindBrainstorm docKind = "brainstorm"
	kindDesign     docKind = "design"
)

var kindSuffixes = []struct {
	suffix string
	kind   docKind
}{
	{".epic.md", kindEpic},
	{".story.md", kindStory},
	{".brainstorm.md", kindBrainstorm},
	{".design.md", kindDesign},
	{".prd.md", kindDesign}, // legacy: the design doc before designman renamed the artifact
}

// docKindOf is the kind a file name's suffix gives a source document, "" for any other file.
func docKindOf(path string) docKind {
	normalised := strings.ReplaceAll(path, `\`, "/")
	name := normalised[strings.LastIndex(normalised, "/")+1:]
	for _, s := range kindSuffixes {
		if strings.HasSuffix(name, s.suffix) {
			return s.kind
		}
	}
	return ""
}

// bulkHeadingFor is `Epic OQ`, `Story OQ`, … the bulk subsection heading.
func bulkHeadingFor(kind docKind) string {
	return strings.ToUpper(string(kind[:1])) + string(kind[1:]) + " OQ"
}

// docKindFromBulkHeading reads `Story` back as the kind it names, case ignored; "" for an unknown one.
func docKindFromBulkHeading(label string) docKind {
	lowered := strings.ToLower(label)
	for _, kind := range []docKind{kindEpic, kindStory, kindBrainstorm, kindDesign} {
		if lowered == string(kind) {
			return kind
		}
	}
	return ""
}

var stemSuffixRe = regexp.MustCompile(`\.(epic|story|brainstorm|design|prd)\.md$`)

type span struct{ start, end int }

// entry is one Gap or Open Question block; resolution is "" when absent or empty.
type entry struct {
	key        *entryKey
	head       string // verbatim head line without its bullet
	question   string // head text plus its continuation lines
	resolution string
	span       span
	headLine   *labelledLine
	fields     []*labelledLine // in source order
	line       int             // 1-based, of the head line
}

type docSection struct {
	span    span
	entries []*entry
}

type sourceDoc struct {
	path     string
	kind     docKind
	infix    string // "" when none
	text     string
	section  *docSection
	warnings []string
}

type bulkDoc struct {
	sourcePath string // relative path of the source, as written in the `### … OQ (path)` heading
	kind       docKind
	infix      string
	entries    []*entry
}

type bulkFile struct {
	path       string
	text       string
	lastUpdate string
	docs       []*bulkDoc
}

func isFilled(value string) bool { return trimJS(value) != "" }

func refOf(e *entry, source string) EntryRef {
	ref := EntryRef{Head: e.head, Source: source}
	if e.key != nil {
		key := e.key.text
		ref.Key = &key
	}
	return ref
}
