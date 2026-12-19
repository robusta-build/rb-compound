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

// entry is one Gap or Open Question block; answer is "" when absent or empty.
type entry struct {
	key      *entryKey
	head     string // verbatim head line without its bullet
	question string // head text plus its continuation lines
	answer   string
	span     span
	headLine *labelledLine
	fields   []*labelledLine // in source order
	line     int             // 1-based, of the head line
	extras   yamlFields      // the entry's rbc and its unknown keys, bulk only
}

type docSection struct {
	span    span
	entries []*entry
}

type sourceDoc struct {
	path     string
	kind     docKind
	infix    string // "" when none
	rbc      string // the frontmatter rbc, "" when none
	text     string
	section  *docSection
	warnings []string
}

type bulkDoc struct {
	sourcePath string // relative path of the source, as written in the `### … OQ (path)` heading
	kind       docKind
	infix      string
	storyName  string // the `## Story` name the Markdown form read, "" when rebuilt
	entries    []*entry
}

// bulkFile is the bulk model, read from one form or merged from both; the fields of one form stay empty in the other.
type bulkFile struct {
	path       string
	text       string
	lastUpdate string     // Markdown `**Last update:**`
	epicSlug   string     // Markdown `**Epic:**`
	epicInfix  string     // Markdown `# Epic`
	version    string     // YAML `rbc`, "" when absent or not a scalar
	extras     yamlFields // project, module and the unknown keys of the bulk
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
