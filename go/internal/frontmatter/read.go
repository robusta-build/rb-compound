package frontmatter

import (
	"sort"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

type reader struct {
	lines   []string
	meta    Meta
	repairs []Repair
	seen    map[string]bool
}

func newReader(lines []string) *reader {
	return &reader{lines: lines, seen: map[string]bool{}}
}

// read runs the strict pass, then the line pass when the library rejects the block.
func (r *reader) read() *LineError {
	ok, err := r.strict()
	if err != nil {
		return err
	}
	if !ok {
		r.meta, r.repairs, r.seen = nil, nil, map[string]bool{}
		if err := r.linePass(); err != nil {
			return err
		}
	}
	sort.SliceStable(r.repairs, func(i, j int) bool { return r.repairs[i].Line < r.repairs[j].Line })
	return nil
}

func (r *reader) strict() (bool, *LineError) {
	var root yaml.Node
	if yaml.Unmarshal([]byte(strings.Join(r.lines, "\n")), &root) != nil {
		return false, nil
	}
	var pairs []*yaml.Node
	if root.Kind == yaml.DocumentNode && len(root.Content) > 0 {
		m := root.Content[0]
		if m.Kind != yaml.MappingNode || m.Style&yaml.FlowStyle != 0 {
			return false, nil
		}
		pairs = m.Content
	} else if root.Kind != 0 && root.Kind != yaml.DocumentNode {
		return false, nil
	}
	for i := 0; i < len(pairs); i += 2 {
		k := pairs[i]
		if k.Kind != yaml.ScalarNode || k.Style != 0 || !validKey(k.Value) || k.Anchor != "" {
			return false, nil
		}
	}
	for i := 0; i < len(pairs); i += 2 {
		k, v := pairs[i], pairs[i+1]
		idx := k.Line - 1
		if reason := nodeReason(v); reason != "" {
			return false, r.fail(idx, reason)
		}
		if r.continued(idx) {
			return false, r.fail(idx, StructuredValue)
		}
		r.add(idx, k.Value, v.Value, false, k.LineComment != "" || v.LineComment != "")
	}
	r.scanBlankAndComments()
	return true, nil
}

func (r *reader) linePass() *LineError {
	for idx, s := range r.lines {
		if isBlank(s) || isCommentLine(s) {
			continue
		}
		colon := strings.IndexByte(s, ':')
		if colon < 0 || s[0] == ' ' || s[0] == '\t' {
			return r.fail(idx, NotKeyValue)
		}
		key := strings.TrimRight(s[:colon], " \t")
		if !validKey(key) {
			return r.fail(idx, NotKeyValue)
		}
		if v, ok := parseAlone(s, key); ok {
			if reason := nodeReason(v); reason != "" {
				return r.fail(idx, reason)
			}
			if r.continued(idx) {
				return r.fail(idx, StructuredValue)
			}
			r.add(idx, key, v.Value, false, v.LineComment != "")
			continue
		}
		raw := strings.TrimSpace(s[colon+1:])
		if reason := textReason(raw); reason != "" {
			return r.fail(idx, reason)
		}
		if r.continued(idx) {
			return r.fail(idx, StructuredValue)
		}
		value, comment := splitComment(raw)
		r.add(idx, key, value, true, comment)
	}
	r.scanBlankAndComments()
	return nil
}

func (r *reader) fail(idx int, reason Reason) *LineError {
	return &LineError{Line: idx + 2, Text: r.lines[idx], Reason: reason}
}

func (r *reader) report(idx int, kind RepairKind) {
	r.repairs = append(r.repairs, Repair{Line: idx + 2, Text: r.lines[idx], Kind: kind})
}

func (r *reader) scanBlankAndComments() {
	for idx, s := range r.lines {
		switch {
		case isBlank(s):
			r.report(idx, Blank)
		case isCommentLine(s):
			r.report(idx, Comment)
		}
	}
}

func (r *reader) add(idx int, key, value string, repaired, comment bool) {
	if repaired {
		r.report(idx, Repaired)
	}
	if comment {
		r.report(idx, Comment)
	}
	if r.seen[key] {
		r.report(idx, RepeatedKey)
		return
	}
	if value == "" {
		r.report(idx, EmptyValue)
		return
	}
	r.seen[key] = true
	entry := Entry{Key: key, Value: value}
	if !isKnown(key) && !repaired && !comment {
		entry.Raw = r.lines[idx]
	}
	r.meta = append(r.meta, entry)
}

// continued tells whether the next line holding content is indented under the key line.
func (r *reader) continued(idx int) bool {
	for _, s := range r.lines[idx+1:] {
		if isBlank(s) || isCommentLine(s) {
			continue
		}
		return s[0] == ' ' || s[0] == '\t'
	}
	return false
}

func nodeReason(v *yaml.Node) Reason {
	switch {
	case v.Kind == yaml.AliasNode, v.Anchor != "", v.Style&yaml.TaggedStyle != 0:
		return UnsupportedYAML
	case v.Kind != yaml.ScalarNode, v.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0, strings.ContainsAny(v.Value, "\r\n"):
		return StructuredValue
	}
	return ""
}

func textReason(raw string) Reason {
	switch {
	case raw == "":
		return ""
	case strings.ContainsRune("|>", rune(raw[0])):
		return StructuredValue
	case strings.ContainsRune("&*!", rune(raw[0])):
		return UnsupportedYAML
	}
	return ""
}

// parseAlone reads one line as YAML; ok when it is the single pair `key: value`.
func parseAlone(line, key string) (value *yaml.Node, ok bool) {
	var n yaml.Node
	if yaml.Unmarshal([]byte(line), &n) != nil || n.Kind != yaml.DocumentNode || len(n.Content) != 1 {
		return nil, false
	}
	m := n.Content[0]
	if m.Kind != yaml.MappingNode || m.Style&yaml.FlowStyle != 0 || len(m.Content) != 2 {
		return nil, false
	}
	k := m.Content[0]
	if k.Kind != yaml.ScalarNode || k.Style != 0 || k.Value != key {
		return nil, false
	}
	return m.Content[1], true
}

// splitComment unquotes a value read by hand and drops its trailing ` #` comment.
func splitComment(raw string) (value string, comment bool) {
	if raw == "" {
		return "", false
	}
	if raw[0] == '#' {
		return "", true
	}
	if raw[0] == '\'' || raw[0] == '"' {
		end := closingQuote(raw)
		if end < 0 {
			return raw, false
		}
		rest := raw[end+1:]
		switch {
		case strings.TrimSpace(rest) == "":
			return unquote(raw[1:end], raw[0]), false
		case (rest[0] == ' ' || rest[0] == '\t') && strings.HasPrefix(strings.TrimSpace(rest), "#"):
			return unquote(raw[1:end], raw[0]), true
		}
		return raw, false
	}
	if i := strings.Index(raw, " #"); i >= 0 {
		return strings.TrimSpace(raw[:i]), true
	}
	if i := strings.Index(raw, "\t#"); i >= 0 {
		return strings.TrimSpace(raw[:i]), true
	}
	return raw, false
}

func closingQuote(s string) int {
	q := s[0]
	for i := 1; i < len(s); i++ {
		switch {
		case q == '"' && s[i] == '\\':
			i++
		case s[i] != q:
		case q == '\'' && i+1 < len(s) && s[i+1] == '\'':
			i++
		default:
			return i
		}
	}
	return -1
}

func unquote(inner string, q byte) string {
	if q == '\'' {
		return strings.ReplaceAll(inner, "''", "'")
	}
	if u, err := strconv.Unquote(`"` + inner + `"`); err == nil {
		return u
	}
	return inner
}

func isBlank(s string) bool       { return strings.TrimSpace(s) == "" }
func isCommentLine(s string) bool { return strings.HasPrefix(strings.TrimSpace(s), "#") }

func validKey(k string) bool {
	if k == "" || !isLetter(k[0]) {
		return false
	}
	for i := 1; i < len(k); i++ {
		if c := k[i]; !isLetter(c) && !(c >= '0' && c <= '9') && c != '_' && c != '-' {
			return false
		}
	}
	return true
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
