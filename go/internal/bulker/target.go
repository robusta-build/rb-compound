package bulker

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// flavour is the path grammar of a platform: its separator and its case rule. The functions are pure, so the Windows rules run on any host.
type flavour struct {
	sep             byte // '/' or '\\'
	caseInsensitive bool
}

func hostFlavour() flavour {
	switch runtime.GOOS {
	case "windows":
		return flavour{sep: '\\', caseInsensitive: true}
	case "darwin":
		return flavour{sep: '/', caseInsensitive: true}
	}
	return flavour{sep: '/'}
}

func (f flavour) isSep(c byte) bool { return c == '/' || (f.sep == '\\' && c == '\\') }

func (f flavour) sepString() string { return string(f.sep) }

// split cuts the volume (`C:` or `\\host\share`) from the rest; posix has none.
func (f flavour) split(p string) (volume, rest string) {
	if f.sep != '\\' {
		return "", p
	}
	if len(p) >= 2 && p[1] == ':' && (p[0] >= 'a' && p[0] <= 'z' || p[0] >= 'A' && p[0] <= 'Z') {
		return p[:2], p[2:]
	}
	if len(p) >= 3 && f.isSep(p[0]) && f.isSep(p[1]) && !f.isSep(p[2]) {
		i := 2
		for segments := 0; segments < 2; segments++ {
			for i < len(p) && !f.isSep(p[i]) {
				i++
			}
			if segments == 0 && i < len(p) {
				i++
			}
		}
		return `\\` + strings.ReplaceAll(strings.TrimLeft(p[2:i], `\/`), "/", `\`), p[i:]
	}
	return "", p
}

func (f flavour) isAbsolute(p string) bool {
	volume, rest := f.split(p)
	if strings.HasPrefix(volume, `\\`) {
		return true
	}
	return len(rest) > 0 && f.isSep(rest[0])
}

func (f flavour) segments(rest string) []string {
	if f.sep == '\\' {
		rest = strings.ReplaceAll(rest, "/", `\`)
	}
	return strings.Split(rest, f.sepString())
}

func (f flavour) normalize(p string) string {
	volume, rest := f.split(p)
	absolute := len(rest) > 0 && f.isSep(rest[0])
	var kept []string
	for _, s := range f.segments(rest) {
		switch {
		case s == "" || s == ".":
		case s == "..":
			if len(kept) > 0 && kept[len(kept)-1] != ".." {
				kept = kept[:len(kept)-1]
			} else if !absolute {
				kept = append(kept, "..")
			}
		default:
			kept = append(kept, s)
		}
	}
	out := strings.Join(kept, f.sepString())
	if absolute {
		out = f.sepString() + out
	}
	if volume == "" && out == "" {
		return "."
	}
	return volume + out
}

func (f flavour) join(parts ...string) string {
	var kept []string
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	return f.normalize(strings.Join(kept, f.sepString()))
}

// resolve is p against base when p is relative.
func (f flavour) resolve(base, p string) string {
	if f.isAbsolute(p) {
		return f.normalize(p)
	}
	return f.normalize(base + f.sepString() + p)
}

func (f flavour) dirname(p string) string {
	volume, rest := f.split(p)
	trimmed := strings.TrimRight(rest, f.separators())
	if trimmed == "" && rest != "" {
		return volume + rest[:1]
	}
	i := strings.LastIndexAny(trimmed, f.separators())
	switch {
	case i < 0 && volume != "":
		return volume
	case i < 0:
		return "."
	case i == 0:
		return volume + trimmed[:1]
	}
	return volume + trimmed[:i]
}

func (f flavour) separators() string {
	if f.sep == '\\' {
		return `\/`
	}
	return "/"
}

func (f flavour) basename(p string) string {
	_, rest := f.split(p)
	trimmed := strings.TrimRight(rest, f.separators())
	return trimmed[strings.LastIndexAny(trimmed, f.separators())+1:]
}

// relative is the path from `from` to `to`, both absolute; to itself when the volumes differ.
func (f flavour) relative(from, to string) string {
	fromVolume, fromRest := f.split(f.normalize(from))
	toVolume, toRest := f.split(f.normalize(to))
	same := func(a, b string) bool {
		if f.caseInsensitive {
			return strings.EqualFold(a, b)
		}
		return a == b
	}
	if !same(fromVolume, toVolume) {
		return to
	}
	a := f.nonEmpty(f.segments(fromRest))
	b := f.nonEmpty(f.segments(toRest))
	common := 0
	for common < len(a) && common < len(b) && same(a[common], b[common]) {
		common++
	}
	var out []string
	for range a[common:] {
		out = append(out, "..")
	}
	out = append(out, b[common:]...)
	return strings.Join(out, f.sepString())
}

func (f flavour) nonEmpty(parts []string) []string {
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func stripWin32Prefix(p string) string { return strings.TrimPrefix(p, `\\?\`) }

func (f flavour) comparable(p string) string {
	n := f.normalize(stripWin32Prefix(p))
	if f.caseInsensitive {
		n = strings.ToLower(n)
	}
	return strings.TrimRight(n, f.sepString())
}

// isWithin is true when the candidate is the root itself or lies under it, compared with the platform's separator and case rule.
func (f flavour) isWithin(root, candidate string) bool {
	a, b := f.comparable(root), f.comparable(candidate)
	return b == a || strings.HasPrefix(b, a+f.sepString())
}

// targetEnv is everything platform-dependent, injected so the Windows rules are unit-testable from any host.
type targetEnv struct {
	flavour
	cwd      string
	realpath func(string) string // symlinks resolved; the input when the path does not exist
	exists   func(string) bool
	isDir    func(string) bool
	readDir  func(string) []string
}

func hostEnv(cwd string) targetEnv {
	return targetEnv{
		flavour: hostFlavour(),
		cwd:     cwd,
		realpath: func(p string) string {
			if real, err := filepath.EvalSymlinks(p); err == nil {
				return real
			}
			return p
		},
		exists: func(p string) bool { _, err := os.Stat(p); return err == nil },
		isDir: func(p string) bool {
			info, err := os.Stat(p)
			return err == nil && info.IsDir()
		},
		readDir: func(p string) []string {
			entries, err := os.ReadDir(p)
			if err != nil {
				return nil
			}
			names := make([]string, len(entries))
			for i, e := range entries {
				names[i] = e.Name()
			}
			return names
		},
	}
}

type refusal struct {
	kind    string // "usage" or "outside"
	message string
}

type target struct {
	input    string
	dir      string // absolute epic folder
	slug     string // `<epic>` of `<epic>.bulk.md`
	bulkPath string // the Markdown form
	yamlPath string // the YAML form
	epicPath string // "" when the folder carries no epic
	root     string
}

var projectMarkers = []string{"CLAUDE.md", ".claude"}

// findProjectRoot is the nearest ancestor of `from` holding a project marker.
func (e targetEnv) findProjectRoot(from string) (string, bool) {
	current := e.resolve(e.cwd, from)
	for {
		for _, marker := range projectMarkers {
			if e.exists(e.join(current, marker)) {
				return current, true
			}
		}
		parent := e.dirname(current)
		if parent == current {
			return "", false
		}
		current = parent
	}
}

// realpathDeep resolves symlinks as far as the path exists, then re-appends the part that does not yet.
func (e targetEnv) realpathDeep(p string) string {
	var tail []string
	current := e.resolve(e.cwd, p)
	for {
		if e.exists(current) {
			return e.join(append([]string{e.realpath(current)}, tail...)...)
		}
		parent := e.dirname(current)
		if parent == current {
			return e.resolve(e.cwd, p)
		}
		tail = append([]string{e.basename(current)}, tail...)
		current = parent
	}
}

// toAbsolute reads a target relative or absolute, with either separator.
func (e targetEnv) toAbsolute(raw string) string {
	input := raw
	if e.sep == '\\' {
		input = stripWin32Prefix(raw)
	}
	direct := e.resolve(e.cwd, input)
	if e.exists(direct) || !strings.Contains(input, `\`) {
		return direct
	}
	// A posix run given a Windows-style path: `\` is a separator, not a file name.
	return e.resolve(e.cwd, strings.ReplaceAll(input, `\`, "/"))
}

const (
	epicSuffix     = ".epic.md"
	bulkSuffix     = ".bulk.md"
	bulkYAMLSuffix = ".bulk.yaml"
)

func (e targetEnv) slugOfDirectory(dir string) (slug, epicPath string) {
	var epics []string
	for _, name := range e.readDir(dir) {
		if strings.HasSuffix(name, epicSuffix) {
			epics = append(epics, name)
		}
	}
	sort.Strings(epics)
	if len(epics) > 0 {
		return strings.TrimSuffix(epics[0], epicSuffix), e.join(dir, epics[0])
	}
	// A feature that stands alone carries no `.epic.md`; the folder name names its bulk.
	return e.basename(dir), ""
}

// resolveTarget judges the project boundary before any file content is read; a target outside the project is refused, not resolved.
func (e targetEnv) resolveTarget(input, cwd string) (target, *refusal) {
	if trimJS(input) == "" {
		return target{}, &refusal{"usage", "a target is required: an epic folder, an <epic>.epic.md, an <epic>.bulk.md or an <epic>.bulk.yaml"}
	}
	scoped := e
	scoped.cwd = cwd
	root, found := scoped.findProjectRoot(cwd)
	if !found {
		return target{}, &refusal{"outside", "no Claude project found from " + cwd + ": no ancestor carries a CLAUDE.md or a .claude directory"}
	}
	realRoot := scoped.realpathDeep(root)
	real := scoped.realpathDeep(scoped.toAbsolute(input))
	if !scoped.isWithin(realRoot, real) {
		return target{}, &refusal{"outside", input + " resolves to " + real + ", outside the current Claude project " + realRoot}
	}
	if !scoped.exists(real) {
		return target{}, &refusal{"usage", "target not found: " + input}
	}
	if scoped.isDir(real) {
		slug, epicPath := scoped.slugOfDirectory(real)
		return target{input, real, slug, scoped.join(real, slug+bulkSuffix), scoped.join(real, slug+bulkYAMLSuffix), epicPath, realRoot}, nil
	}
	name := scoped.basename(real)
	suffix := ""
	for _, candidate := range []string{epicSuffix, bulkSuffix, bulkYAMLSuffix} {
		if strings.HasSuffix(name, candidate) {
			suffix = candidate
		}
	}
	if suffix == "" {
		return target{}, &refusal{"usage", "target must be an epic folder, an <epic>.epic.md, an <epic>.bulk.md or an <epic>.bulk.yaml, got " + name}
	}
	dir := scoped.dirname(real)
	slug := strings.TrimSuffix(name, suffix)
	epicCandidate := scoped.join(dir, slug+epicSuffix)
	epicPath := ""
	if scoped.exists(epicCandidate) {
		epicPath = epicCandidate
	}
	return target{input, dir, slug, scoped.join(dir, slug+bulkSuffix), scoped.join(dir, slug+bulkYAMLSuffix), epicPath, realRoot}, nil
}
