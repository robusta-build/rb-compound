package bulker

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

// yamlTexts are the entry fields read as text, in writing order, with their Markdown label.
var yamlTexts = []struct{ key, label string }{
	{"proposition", "Proposition"}, {"rationale", "Rationale"}, {"rloq", "Rloq"}, {"route", "Route"}, {"answer", "Answer"},
}

// rebuiltKeys are the bulk keys bulker writes itself; neither form keeps them as unknown keys.
var rebuiltKeys = []string{"rbc", "epic", "infix", "title", "featureStatement", "context", "questions"}

// entryTextKeys are the entry keys read as text; the others are kept as they are.
var entryTextKeys = []string{"source", "key", "question", "proposition", "rationale", "rloq", "route", "answer"}

const format01 = "bulkFormat"

var yamlErrorLineRe = regexp.MustCompile(`line (\d+)`)

func yamlErrorLine(err error) int {
	if m := yamlErrorLineRe.FindStringSubmatch(err.Error()); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return 1
}

// parseYAMLBulk reads `<epic>.bulk.yaml`. The text fields are read as the text of their scalar whatever tag YAML resolves; the
// header keys bulker rebuilds are not read, the others are kept with their YAML value.
func parseYAMLBulk(text, path string) (*bulkFile, *ParseError) {
	fail := func(line int, reason string) (*bulkFile, *ParseError) {
		return nil, &ParseError{path, max(line, 1), reason}
	}
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
		return fail(yamlErrorLine(err), "not YAML: "+err.Error())
	}
	if len(doc.Content) == 0 || resolveAlias(doc.Content[0]).Kind != yaml.MappingNode {
		return fail(doc.Line, "the root is not a mapping")
	}
	root := resolveAlias(doc.Content[0])
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value == format01 {
			value, _, _ := scalarText(root.Content[i+1])
			return fail(root.Content[i].Line, "bulk format 0.1 ("+format01+": "+value+") is not read: rebuild the bulk with rbc bulker <target> --yaml")
		}
	}
	if repeated := repeatedKey(root); repeated != nil {
		return fail(repeated.Line, "key `"+repeated.Value+"` repeated in one mapping")
	}
	if bad := nonScalarKey(root); bad != nil {
		return fail(bad.Line, "a key that is not a scalar")
	}
	x := newExpansion()

	bulk := &bulkFile{path: path, text: text}
	var questions *yaml.Node
	for i := 0; i+1 < len(root.Content); i += 2 {
		key, value := resolveAlias(root.Content[i]).Value, root.Content[i+1]
		switch key {
		case "rbc":
			if v, present, ok := scalarText(value); ok && present {
				bulk.version = v
			}
		case "infix":
			if v, present, ok := scalarText(value); ok && present {
				bulk.epicInfix = v
			}
		case "questions":
			questions = resolveAlias(value)
		case "epic", "title", "featureStatement", "context":
		default:
			kept, rerr := x.normalise(value)
			if rerr != nil {
				return fail(rerr.line, rerr.reason)
			}
			bulk.extras = append(bulk.extras, yamlField{key, kept})
		}
	}
	if questions == nil || questions.Kind != yaml.SequenceNode {
		line := root.Line
		if questions != nil {
			line = questions.Line
		}
		return fail(line, "no `questions` sequence")
	}

	keys := map[string]bool{}
	byPath := map[string]*bulkDoc{}
	for _, item := range questions.Content {
		item = resolveAlias(item)
		if item.Kind != yaml.MappingNode {
			return fail(item.Line, "a question that is not a mapping")
		}
		if bad := nonScalarKey(item); bad != nil {
			return fail(bad.Line, "a key that is not a scalar")
		}
		e, source, perr := yamlEntry(item, path, x)
		if perr != nil {
			return nil, perr
		}
		if keys[e.key.text] {
			return fail(e.headLine.line, "key `"+e.key.text+"` in two entries")
		}
		keys[e.key.text] = true
		doc := byPath[source]
		if doc == nil {
			doc = &bulkDoc{sourcePath: source, kind: sourceKind(source), infix: e.key.infix}
			byPath[source] = doc
			bulk.docs = append(bulk.docs, doc)
		}
		doc.entries = append(doc.entries, e)
	}
	return bulk, nil
}

func nonScalarKey(m *yaml.Node) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if resolveAlias(m.Content[i]).Kind != yaml.ScalarNode {
			return m.Content[i]
		}
	}
	return nil
}

func sourceKind(sourcePath string) docKind {
	if kind := docKindOf(sourcePath); kind != "" {
		return kind
	}
	return kindDesign
}

// yamlEntry builds an entry from one question mapping, its texts as the Markdown lines they give.
func yamlEntry(item *yaml.Node, path string, x *expansion) (*entry, string, *ParseError) {
	texts := map[string]string{}
	lines := map[string]int{}
	var extras yamlFields
	for i := 0; i+1 < len(item.Content); i += 2 {
		key, value := resolveAlias(item.Content[i]).Value, item.Content[i+1]
		if !contains(entryTextKeys, key) {
			kept, rerr := x.normalise(value)
			if rerr != nil {
				return nil, "", &ParseError{path, max(rerr.line, 1), rerr.reason}
			}
			extras = append(extras, yamlField{key, kept})
			continue
		}
		text, present, ok := scalarText(value)
		if !ok {
			return nil, "", &ParseError{path, value.Line, "field `" + key + "` is not a scalar"}
		}
		if present {
			texts[key], lines[key] = text, value.Line
		}
	}
	for _, required := range []string{"source", "key", "question"} {
		if _, ok := texts[required]; !ok {
			return nil, "", &ParseError{path, item.Line, "an entry without `" + required + "`"}
		}
	}
	key := parseKey(texts["key"])
	if key == nil {
		return nil, "", &ParseError{path, lines["key"], "key `" + texts["key"] + "` breaks the entry key grammar"}
	}
	head := lineOfYAML(texts["key"], texts["question"])
	head.line = lines["key"]
	e := &entry{key: key, head: head.label + head.sep + head.text, question: valueOf(head), headLine: head, line: item.Line, extras: extras}
	for _, field := range yamlTexts {
		if value, ok := texts[field.key]; ok {
			line := lineOfYAML(field.label, value)
			e.fields = append(e.fields, line)
			if field.label == "Answer" {
				e.answer = valueOf(line)
			}
		}
	}
	return e, texts["source"], nil
}

// leftOutOfYAML is why an entry stays out of the YAML form: "keyless", "utf8", or "" when it enters it.
func leftOutOfYAML(e *entry, sourcePath string) string {
	if e.key == nil {
		return "keyless"
	}
	texts := []string{sourcePath, yamlValue(e.headLine)}
	for _, f := range e.fields {
		texts = append(texts, yamlValue(f))
	}
	for _, text := range texts {
		if !utf8.ValidString(text) {
			return "utf8"
		}
	}
	return ""
}

func fieldOf(e *entry, label string) *labelledLine {
	for _, f := range e.fields {
		if f.label == label {
			return f
		}
	}
	return nil
}

// plainScalar is an rbc as bulker writes it: a scalar without quotes when YAML allows it, any other node as it is.
func plainScalar(n *yaml.Node) *yaml.Node {
	if n.Kind != yaml.ScalarNode {
		return n
	}
	out := *n
	out.Style = 0
	return &out
}

func yamlEntryNode(e *entry, sourcePath string) *yaml.Node {
	fields := yamlFields{
		{"source", stringNode(sourcePath)},
		{"key", stringNode(e.key.text)},
		{"question", stringNode(yamlValue(e.headLine))},
	}
	for _, field := range yamlTexts {
		line := fieldOf(e, field.label)
		if line == nil || field.label == "Answer" && !isFilled(e.answer) {
			continue
		}
		fields = append(fields, yamlField{field.key, stringNode(yamlValue(line))})
	}
	if rbc := e.extras.get("rbc"); rbc != nil {
		fields = append(fields, yamlField{"rbc", plainScalar(rbc)})
	}
	return mappingOf(append(fields, e.extras.without(append([]string{"rbc"}, entryTextKeys...)...)...))
}

// renderYAMLBulk renders the YAML form, keyless and non-UTF-8 entries left out.
func renderYAMLBulk(version string, header epicHeader, extras yamlFields, docs []*bulkDoc) string {
	fields := yamlFields{{"rbc", plainString(version)}}
	kept := extras.without(rebuiltKeys...).firstly("project", "module")
	for _, key := range []string{"project", "module"} {
		if value := kept.get(key); value != nil {
			fields = append(fields, yamlField{key, value})
		}
	}
	for _, field := range []struct{ key, value string }{
		{"epic", header.epic}, {"infix", header.infix}, {"title", header.title}, {"featureStatement", header.featureStatement}, {"context", header.context},
	} {
		if field.value != "" && utf8.ValidString(field.value) {
			fields = append(fields, yamlField{field.key, stringNode(field.value)})
		}
	}
	fields = append(fields, kept.without("project", "module")...)
	questions := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	for _, doc := range docs {
		for _, e := range doc.entries {
			if leftOutOfYAML(e, doc.sourcePath) == "" {
				questions.Content = append(questions.Content, yamlEntryNode(e, doc.sourcePath))
			}
		}
	}
	fields = append(fields, yamlField{"questions", questions})
	return encode(mappingOf(fields))
}

// representable: a YAML text bound for the Markdown form or a source, its trailing line breaks dropped, that the entry grammar
// reads back as the same text.
func representable(value string) bool {
	trimmed := strings.TrimRight(value, "\n")
	if strings.ContainsAny(trimmed, "\r  ") {
		return false
	}
	lines := strings.Split(trimmed, "\n")
	for _, line := range lines[1:] {
		if isBlank(line) || headingLevel(line) > 0 || parseHeadLine(line) != nil || parseBulkFieldLine(line) != nil || parseUnknownFieldLine(line) != nil {
			return false
		}
	}
	return true
}

// unrepresentableLine is the first line of e built from a YAML text the Markdown cannot carry, nil when none.
func unrepresentableLine(e *entry) *labelledLine {
	for _, l := range append([]*labelledLine{e.headLine}, e.fields...) {
		if l.yaml != nil && !representable(*l.yaml) {
			return l
		}
	}
	return nil
}
