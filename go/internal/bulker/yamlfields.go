package bulker

import (
	"bytes"
	"strings"

	"go.yaml.in/yaml/v3"
)

// yamlField is one key of a YAML mapping bulker keeps without reading it: project, module, an unknown key, an entry's rbc.
type yamlField struct {
	key   string
	value *yaml.Node
}

type yamlFields []yamlField

func (f yamlFields) get(key string) *yaml.Node {
	for _, field := range f {
		if field.key == key {
			return field.value
		}
	}
	return nil
}

func (f yamlFields) without(keys ...string) yamlFields {
	var out yamlFields
	for _, field := range f {
		if !contains(keys, field.key) {
			out = append(out, field)
		}
	}
	return out
}

// union is the keys of winner in their order, then the keys of f that winner lacks.
func (f yamlFields) union(winner yamlFields) yamlFields {
	out := append(yamlFields{}, winner...)
	for _, field := range f {
		if winner.get(field.key) == nil {
			out = append(out, field)
		}
	}
	return out
}

// firstly is f with the given keys first, in that order, then the others in their order.
func (f yamlFields) firstly(keys ...string) yamlFields {
	var out yamlFields
	for _, key := range keys {
		if value := f.get(key); value != nil {
			out = append(out, yamlField{key, value})
		}
	}
	return append(out, f.without(keys...)...)
}

func contains(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}

func keyNode(key string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}
}

func plainString(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
}

// stringNode is one line in double quotes, several in a literal block; the encoder falls back to double quotes when the block cannot
// hold the text.
func stringNode(value string) *yaml.Node {
	style := yaml.DoubleQuotedStyle
	if strings.Contains(value, "\n") {
		style = yaml.LiteralStyle
	}
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value, Style: style}
}

func mappingOf(fields yamlFields) *yaml.Node {
	m := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	for _, field := range fields {
		m.Content = append(m.Content, keyNode(field.key), field.value)
	}
	return m
}

// encode writes one YAML document, indented by two spaces, without `---`.
func encode(node *yaml.Node) string {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(node); err != nil {
		panic("bulker: the YAML encoder refused a node: " + err.Error())
	}
	enc.Close()
	return buf.String()
}

// flowLine is fields as one YAML flow mapping on one line.
func flowLine(fields yamlFields) string {
	m := mappingOf(fields)
	m.Style = yaml.FlowStyle
	return strings.TrimSuffix(encode(m), "\n")
}

// parseFlowMapping reads a `Yaml` line of the Markdown form, its aliases expanded within the budget of x shared by the whole form;
// the reason is "" when the text is one flow mapping.
func parseFlowMapping(text string, x *expansion) (yamlFields, string) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
		return nil, "not YAML: " + err.Error()
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode || doc.Content[0].Style&yaml.FlowStyle == 0 {
		return nil, "not one YAML flow mapping"
	}
	if repeated := repeatedKey(doc.Content[0]); repeated != nil {
		return nil, "key `" + repeated.Value + "` repeated in one mapping"
	}
	fields, rerr := fieldsOf(doc.Content[0], x)
	if rerr != nil {
		return nil, rerr.reason
	}
	return fields, ""
}

// readError is a YAML text bulker refuses to read, at a line.
type readError struct {
	line   int
	reason string
}

// fieldsOf is the keys of a mapping and their normalised values; a key that is not a scalar is refused.
func fieldsOf(m *yaml.Node, x *expansion) (yamlFields, *readError) {
	var fields yamlFields
	for i := 0; i+1 < len(m.Content); i += 2 {
		key := resolveAlias(m.Content[i])
		if key.Kind != yaml.ScalarNode {
			return nil, &readError{m.Content[i].Line, "a key that is not a scalar"}
		}
		value, rerr := x.normalise(m.Content[i+1])
		if rerr != nil {
			return nil, rerr
		}
		fields = append(fields, yamlField{key.Value, value})
	}
	return fields, nil
}

func resolveAlias(n *yaml.Node) *yaml.Node {
	for n.Kind == yaml.AliasNode && n.Alias != nil {
		n = n.Alias
	}
	return n
}

// maxExpandedNodes bounds the copy of one form: the decoder of yaml.Node leaves alias cycles and alias bombs to its caller.
const maxExpandedNodes = 100000

// expansion copies the nodes of one form, refusing an alias that contains itself and a copy past maxExpandedNodes.
type expansion struct {
	left   int
	inside map[*yaml.Node]bool
}

func newExpansion() *expansion {
	return &expansion{left: maxExpandedNodes, inside: map[*yaml.Node]bool{}}
}

// normalise is a copy of n with its aliases expanded, its anchors and tags dropped, its type kept.
func (x *expansion) normalise(n *yaml.Node) (*yaml.Node, *readError) {
	if x.left--; x.left < 0 {
		return nil, &readError{n.Line, "aliases expanding past " + itoa(maxExpandedNodes) + " nodes"}
	}
	if n.Kind == yaml.AliasNode && n.Alias != nil {
		if x.inside[n.Alias] {
			return nil, &readError{n.Line, "an alias that contains itself"}
		}
		x.inside[n.Alias] = true
		defer delete(x.inside, n.Alias)
		return x.normalise(n.Alias)
	}
	out := *n
	out.Anchor = ""
	out.Style &^= yaml.TaggedStyle
	out.HeadComment, out.LineComment, out.FootComment = "", "", ""
	if out.Kind == yaml.ScalarNode {
		switch out.ShortTag() {
		case "!!str", "!!int", "!!float", "!!bool", "!!null", "!!timestamp":
			if out.ShortTag() != "!!str" && out.Style&(yaml.SingleQuotedStyle|yaml.DoubleQuotedStyle) != 0 {
				out.Style = 0
			}
		default:
			out.Tag = "!!str"
		}
	} else {
		out.Tag = ""
	}
	out.Content = nil
	for _, child := range n.Content {
		copied, rerr := x.normalise(child)
		if rerr != nil {
			return nil, rerr
		}
		out.Content = append(out.Content, copied)
	}
	return &out, nil
}

// repeatedKey is the first key repeated in one mapping of n, at any depth; nil when none.
func repeatedKey(n *yaml.Node) *yaml.Node {
	if n.Kind == yaml.MappingNode {
		seen := map[string]bool{}
		for i := 0; i+1 < len(n.Content); i += 2 {
			key := n.Content[i]
			if key.Kind == yaml.ScalarNode {
				if seen[key.Value] {
					return key
				}
				seen[key.Value] = true
			}
		}
	}
	for _, child := range n.Content {
		if repeated := repeatedKey(child); repeated != nil {
			return repeated
		}
	}
	return nil
}

// scalarText is the text of a scalar whatever tag YAML resolves; absent for a !!null, ok false for a node that is no scalar.
func scalarText(n *yaml.Node) (text string, present, ok bool) {
	n = resolveAlias(n)
	if n.Kind != yaml.ScalarNode {
		return "", true, false
	}
	if n.ShortTag() == "!!null" {
		return "", false, true
	}
	return n.Value, true, true
}
