package hook

import (
	"errors"
	"strings"
)

// shellWord is one word after quote removal; literal is false when the shell would expand it.
type shellWord struct {
	text    string
	literal bool
}

// shellSegment is one simple command: its words and the commands nested in its substitutions.
type shellSegment struct {
	words []shellWord
	subs  [][]shellSegment
}

type dialect int

const (
	posix dialect = iota
	powershell
)

const maxNesting = 4

type heredoc struct {
	end  string
	dash bool
}

type lexer struct {
	src      []rune
	i        int
	ps       bool
	depth    int
	heredocs []heredoc
}

// readCommand splits a command into segments with the quoting rules of its shell, and executes nothing.
func readCommand(text string, d dialect) ([]shellSegment, error) {
	return readNested(text, d, 0)
}

func readNested(text string, d dialect, depth int) ([]shellSegment, error) {
	if depth > maxNesting {
		return nil, errors.New("nesting too deep")
	}
	l := &lexer{src: []rune(text), ps: d == powershell, depth: depth}
	return l.commands(false)
}

func (l *lexer) at(offset int) rune {
	if l.i+offset < len(l.src) {
		return l.src[l.i+offset]
	}
	return 0
}

func (l *lexer) startsWith(s string) bool {
	r := []rune(s)
	if l.i+len(r) > len(l.src) {
		return false
	}
	return string(l.src[l.i:l.i+len(r)]) == s
}

type wordBuilder struct {
	text    strings.Builder
	in      bool
	literal bool
}

func (w *wordBuilder) add(r rune) { w.text.WriteRune(r); w.in = true }

func (w *wordBuilder) addString(s string) { w.text.WriteString(s); w.in = true }

func (w *wordBuilder) expand() { w.literal = false; w.in = true }

func (l *lexer) commands(inSub bool) ([]shellSegment, error) {
	var segs []shellSegment
	var seg shellSegment
	w := wordBuilder{literal: true}
	skip := false
	parens := 0
	flush := func() {
		if !w.in {
			return
		}
		if skip {
			skip = false
		} else {
			seg.words = append(seg.words, shellWord{w.text.String(), w.literal})
		}
		w = wordBuilder{literal: true}
	}
	endSegment := func() {
		flush()
		skip = false
		if len(seg.words) > 0 || len(seg.subs) > 0 {
			segs = append(segs, seg)
		}
		seg = shellSegment{}
	}
	for l.i < len(l.src) {
		r := l.src[l.i]
		switch {
		case r == ' ' || r == '\t' || r == '\r':
			flush()
			l.i++
		case r == '\n':
			endSegment()
			l.i++
			if err := l.readHeredocs(); err != nil {
				return nil, err
			}
		case r == '#' && !w.in:
			for l.i < len(l.src) && l.src[l.i] != '\n' {
				l.i++
			}
		case l.ps && r == '<' && l.at(1) == '#' && !w.in:
			end := strings.Index(string(l.src[l.i+2:]), "#>")
			if end < 0 {
				return nil, errors.New("unclosed block comment")
			}
			l.i += 2 + len([]rune(string(l.src[l.i+2:])[:end])) + 2
		case r == ';':
			endSegment()
			l.i++
		case r == '&':
			switch {
			case l.at(1) == '&':
				endSegment()
				l.i += 2
			case !l.ps && l.at(1) == '>':
				flush()
				l.i++
				l.redirect(&w, &skip, &seg)
			case l.ps && !w.in && len(seg.words) == 0:
				l.i++
			default:
				endSegment()
				l.i++
			}
		case r == '|':
			endSegment()
			l.i++
			if l.at(0) == '|' || l.at(0) == '&' {
				l.i++
			}
		case r == '(' || r == '{' && l.ps:
			if r == '(' {
				parens++
			}
			endSegment()
			l.i++
		case r == ')' || r == '}' && l.ps:
			endSegment()
			l.i++
			if r == ')' {
				if parens > 0 {
					parens--
				} else if inSub {
					if len(l.heredocs) > 0 {
						return nil, errors.New("heredoc never closed")
					}
					return segs, nil
				}
			}
		default:
			if err := l.wordPart(&w, &seg, &skip, flush); err != nil {
				return nil, err
			}
		}
	}
	if inSub {
		return nil, errors.New("unclosed substitution")
	}
	endSegment()
	if len(l.heredocs) > 0 {
		return nil, errors.New("heredoc never closed")
	}
	return segs, nil
}

// wordPart consumes the rune at l.i as part of a word, a quote, a substitution or a redirection.
func (l *lexer) wordPart(w *wordBuilder, seg *shellSegment, skip *bool, flush func()) error {
	r := l.src[l.i]
	switch {
	case r == '\'':
		return l.singleQuote(w)
	case r == '"':
		return l.doubleQuote(w, seg)
	case r == '$':
		return l.dollar(w, seg)
	case r == '>' || r == '<' && !l.ps:
		return l.operator(w, seg, skip, flush)
	}
	if l.ps {
		return l.powershellRune(w, seg, flush)
	}
	switch r {
	case '`':
		return l.backtick(w, seg)
	case '\\':
		l.i++
		switch c := l.at(0); {
		case c == 0:
			w.add('\\')
		case c == '\n':
			l.i++
		default:
			w.add(c)
			l.i++
		}
		return nil
	case '*', '?', '[':
		w.expand()
	case '~':
		if !w.in {
			w.expand()
		}
	}
	w.add(r)
	l.i++
	return nil
}

func (l *lexer) powershellRune(w *wordBuilder, seg *shellSegment, flush func()) error {
	r := l.src[l.i]
	switch {
	case r == '`':
		l.i++
		if c := l.at(0); c != 0 && c != '\n' {
			w.add(c)
			l.i++
		} else if c == '\n' {
			l.i++
		}
		return nil
	case r == '@' && !w.in:
		if q := l.at(1); (q == '\'' || q == '"') && (l.at(2) == '\n' || l.at(2) == '\r') {
			closing := "\n" + string(q) + "@"
			end := strings.Index(string(l.src[l.i:]), closing)
			if end < 0 {
				return errors.New("unclosed here-string")
			}
			l.i += len([]rune(string(l.src[l.i:])[:end])) + len([]rune(closing))
			w.expand()
			w.add('@')
			return nil
		}
		w.expand()
	}
	w.add(r)
	l.i++
	return nil
}

func (l *lexer) singleQuote(w *wordBuilder) error {
	l.i++
	w.in = true
	for l.i < len(l.src) {
		r := l.src[l.i]
		if r == '\'' {
			if l.ps && l.at(1) == '\'' {
				w.add('\'')
				l.i += 2
				continue
			}
			l.i++
			return nil
		}
		w.add(r)
		l.i++
	}
	return errors.New("unclosed single quote")
}

func (l *lexer) doubleQuote(w *wordBuilder, seg *shellSegment) error {
	l.i++
	w.in = true
	for l.i < len(l.src) {
		r := l.src[l.i]
		switch {
		case r == '"':
			if l.ps && l.at(1) == '"' {
				w.add('"')
				l.i += 2
				continue
			}
			l.i++
			return nil
		case r == '$':
			if err := l.dollar(w, seg); err != nil {
				return err
			}
		case r == '`' && l.ps:
			l.i++
			if c := l.at(0); c != 0 {
				w.add(c)
				l.i++
			}
		case r == '`':
			if err := l.backtick(w, seg); err != nil {
				return err
			}
		case r == '\\' && !l.ps:
			c := l.at(1)
			switch {
			case c == '"' || c == '\\' || c == '$' || c == '`':
				w.add(c)
				l.i += 2
			case c == '\n':
				l.i += 2
			default:
				w.add('\\')
				l.i++
			}
		default:
			w.add(r)
			l.i++
		}
	}
	return errors.New("unclosed double quote")
}

// dollar reads `$(…)`, `${…}` in PowerShell, or a lone `$`; the word is expanded either way.
func (l *lexer) dollar(w *wordBuilder, seg *shellSegment) error {
	w.expand()
	switch {
	case l.at(1) == '(':
		return l.substitution(w, seg, 2)
	case l.ps && l.at(1) == '{':
		for l.i < len(l.src) && l.src[l.i] != '}' {
			w.add(l.src[l.i])
			l.i++
		}
		if l.i >= len(l.src) {
			return errors.New("unclosed ${")
		}
		w.add('}')
		l.i++
		return nil
	}
	w.add('$')
	l.i++
	return nil
}

// substitution reads a nested command list that starts with prefixLen runes at l.i and ends at its closing parenthesis.
func (l *lexer) substitution(w *wordBuilder, seg *shellSegment, prefixLen int) error {
	if l.depth+1 > maxNesting {
		return errors.New("nesting too deep")
	}
	start := l.i
	l.i += prefixLen
	saved := l.heredocs
	l.heredocs = nil
	l.depth++
	inner, err := l.commands(true)
	l.depth--
	l.heredocs = saved
	if err != nil {
		return err
	}
	w.expand()
	w.addString(string(l.src[start:l.i]))
	seg.subs = append(seg.subs, inner)
	return nil
}

func (l *lexer) backtick(w *wordBuilder, seg *shellSegment) error {
	var inner strings.Builder
	j := l.i + 1
	for ; j < len(l.src); j++ {
		r := l.src[j]
		if r == '`' {
			break
		}
		if r == '\\' && j+1 < len(l.src) && (l.src[j+1] == '`' || l.src[j+1] == '\\' || l.src[j+1] == '$') {
			j++
			r = l.src[j]
		}
		inner.WriteRune(r)
	}
	if j >= len(l.src) {
		return errors.New("unclosed backtick")
	}
	nested, err := readNested(inner.String(), posix, l.depth+1)
	if err != nil {
		return err
	}
	w.expand()
	w.addString(string(l.src[l.i : j+1]))
	seg.subs = append(seg.subs, nested)
	l.i = j + 1
	return nil
}

// operator reads `<(`, `>(`, here-strings, heredocs and redirections; a redirection drops its target word.
func (l *lexer) operator(w *wordBuilder, seg *shellSegment, skip *bool, flush func()) error {
	r := l.src[l.i]
	if !l.ps && l.at(1) == '(' {
		return l.substitution(w, seg, 2)
	}
	if r == '<' && l.startsWith("<<<") {
		flush()
		l.i += 3
		*skip = true
		return nil
	}
	if r == '<' && l.startsWith("<<") {
		flush()
		l.i += 2
		dash := l.at(0) == '-'
		if dash {
			l.i++
		}
		for l.at(0) == ' ' || l.at(0) == '\t' {
			l.i++
		}
		var end strings.Builder
		for l.i < len(l.src) && !strings.ContainsRune(" \t\r\n;&|()<>", l.src[l.i]) {
			if c := l.src[l.i]; c != '\'' && c != '"' && c != '\\' {
				end.WriteRune(c)
			}
			l.i++
		}
		l.heredocs = append(l.heredocs, heredoc{end.String(), dash})
		return nil
	}
	if w.in && w.literal && isDigits(w.text.String()) {
		*w = wordBuilder{literal: true}
	} else {
		flush()
	}
	l.redirect(w, skip, seg)
	return nil
}

// redirect consumes the operator at l.i and makes the next word its target, dropped.
func (l *lexer) redirect(w *wordBuilder, skip *bool, seg *shellSegment) {
	l.i++
	if c := l.at(0); c == '>' || c == '<' {
		l.i++
	}
	if c := l.at(0); c == '&' || c == '|' {
		l.i++
	}
	*skip = true
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// readHeredocs consumes the bodies of the pending heredocs, which start at l.i.
func (l *lexer) readHeredocs() error {
	for _, h := range l.heredocs {
		for {
			if l.i >= len(l.src) {
				return errors.New("heredoc never closed")
			}
			start := l.i
			for l.i < len(l.src) && l.src[l.i] != '\n' {
				l.i++
			}
			line := strings.TrimSuffix(string(l.src[start:l.i]), "\r")
			if l.i < len(l.src) {
				l.i++
			}
			if h.dash {
				line = strings.TrimLeft(line, "\t")
			}
			if line == h.end {
				break
			}
		}
	}
	l.heredocs = nil
	return nil
}
