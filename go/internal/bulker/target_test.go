package bulker

import (
	"sort"
	"strings"
	"testing"
)

// memEnv is a memory file system, so the Windows rules run from a macOS run.
// tree holds files; their parent directories exist; links maps a path prefix to its real location.
func memEnv(f flavour, tree []string, links map[string]string) targetEnv {
	key := func(p string) string {
		if f.caseInsensitive {
			return strings.ToLower(p)
		}
		return p
	}
	files := map[string]bool{}
	dirs := map[string]bool{}
	for _, entry := range tree {
		files[key(entry)] = true
		for dir := f.dirname(entry); ; dir = f.dirname(dir) {
			dirs[key(dir)] = true
			if f.dirname(dir) == dir {
				break
			}
		}
	}
	resolveLink := func(p string) string {
		for from, to := range links {
			if key(p) == key(from) {
				return to
			}
			if strings.HasPrefix(key(p), key(from)+string(f.sep)) {
				return to + p[len(from):]
			}
		}
		return p
	}
	cwd := "/"
	if f.sep == '\\' {
		cwd = `C:\`
	}
	return targetEnv{
		flavour:  f,
		cwd:      cwd,
		realpath: resolveLink,
		exists:   func(p string) bool { p = key(resolveLink(p)); return files[p] || dirs[p] },
		isDir:    func(p string) bool { return dirs[key(resolveLink(p))] },
		readDir: func(p string) []string {
			prefix := key(resolveLink(p)) + string(f.sep)
			var out []string
			for file := range files {
				if strings.HasPrefix(file, prefix) && !strings.Contains(file[len(prefix):], string(f.sep)) {
					out = append(out, file[len(prefix):])
				}
			}
			sort.Strings(out)
			return out
		},
	}
}

var (
	posix = flavour{sep: '/'}
	win32 = flavour{sep: '\\', caseInsensitive: true}
)

var posixTree = []string{
	"/srv/nz/.claude/CLAUDE.md",
	"/srv/nz/.claude/features/better-bulkman/better-bulkman.story.md",
	"/srv/nz/.claude/features/design-pipeline-epic/design-pipeline.epic.md",
	"/srv/nz/.claude/features/design-pipeline-epic/design-pipeline.bulk.md",
	"/srv/nz/.claude/features/alone/alone.story.md",
	"/srv/other/secrets.md",
}

var winTree = []string{
	`C:\Users\Wendel\.claude\CLAUDE.md`,
	`C:\Users\Wendel\.claude\features\better-bulkman\better-bulkman.story.md`,
	`C:\Users\Wendel\.claude\features\design-pipeline-epic\design-pipeline.epic.md`,
	`D:\elsewhere\secrets.md`,
}

func TestPathFlavoursNormaliseResolveAndRelate(t *testing.T) {
	cases := []struct {
		f           flavour
		got, want   string
		description string
	}{
		{posix, posix.normalize("/a/b/../c//d/./"), "/a/c/d", "posix normalize"},
		{posix, posix.normalize(`/a/b\c`), `/a/b\c`, "a backslash is a name on posix"},
		{win32, win32.normalize(`C:/Users\x/../y//z`), `C:\Users\y\z`, "win32 normalize"},
		{win32, win32.normalize(`\\srv\share\a\..\b`), `\\srv\share\b`, "unc"},
		{posix, posix.resolve("/proj", "features/x"), "/proj/features/x", "resolve relative"},
		{posix, posix.resolve("/proj", "/abs/x"), "/abs/x", "resolve absolute"},
		{win32, win32.resolve(`C:\proj`, `features\x`), `C:\proj\features\x`, "win32 resolve"},
		{win32, win32.resolve(`C:\proj`, `D:\abs`), `D:\abs`, "win32 resolve absolute"},
		{posix, posix.dirname("/a/b/c.md"), "/a/b", "dirname"},
		{posix, posix.dirname("/a"), "/", "dirname of a top entry"},
		{win32, win32.dirname(`C:\a\b.md`), `C:\a`, "win32 dirname"},
		{win32, win32.dirname(`C:\a`), `C:\`, "win32 dirname of a top entry"},
		{posix, posix.basename("/a/b/c.md"), "c.md", "basename"},
		{win32, win32.basename(`C:\a\b\`), "b", "win32 basename"},
		{posix, posix.relative("/p/f/x", "/p/f/x/sub/a.md"), "sub/a.md", "relative down"},
		{posix, posix.relative("/p/f/x", "/p/f/y/a.md"), "../y/a.md", "relative across"},
		{win32, win32.relative(`C:\P\f`, `c:\p\F\sub\a.md`), `sub\a.md`, "win32 relative ignores case"},
		{posix, posix.join("/a", "b", "c.md"), "/a/b/c.md", "join"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s: got %q, want %q", c.description, c.got, c.want)
		}
	}
	if !win32.isAbsolute(`C:\x`) || !win32.isAbsolute(`\x`) || !win32.isAbsolute(`\\srv\share\x`) || win32.isAbsolute(`x\y`) || win32.isAbsolute(`C:x`) {
		t.Error("win32 isAbsolute")
	}
	if !posix.isAbsolute("/x") || posix.isAbsolute("x/y") || posix.isAbsolute(`\x`) {
		t.Error("posix isAbsolute")
	}
}

func TestFindProjectRootWalksUpToTheNearestMarker(t *testing.T) {
	env := memEnv(posix, posixTree, nil)
	if got, _ := env.findProjectRoot("/srv/nz/.claude/features/better-bulkman"); got != "/srv/nz/.claude" {
		t.Errorf("got %q", got)
	}
	dotClaude := memEnv(posix, []string{"/work/proj/.claude/settings.json", "/work/proj/src/a.ts"}, nil)
	if got, ok := dotClaude.findProjectRoot("/work/proj/src"); !ok || got != "/work/proj" {
		t.Errorf("a .claude directory is a marker too: %q", got)
	}
	if _, ok := memEnv(posix, []string{"/tmp/a.md"}, nil).findProjectRoot("/tmp"); ok {
		t.Error("no marker, no root")
	}
}

func TestIsWithinComparesWithThePlatformSeparatorAndCaseRule(t *testing.T) {
	if posix.isWithin("/srv/nz/.claude", "/srv/nz/.claude-evil/x.md") || !posix.isWithin("/srv/nz/.claude", "/srv/nz/.claude/x.md") {
		t.Error("a sibling prefix is not a child")
	}
	if !posix.isWithin("/srv/nz/.claude", "/srv/nz/.claude") || !posix.isWithin("/srv/nz/.claude/", "/srv/nz/.claude//x") {
		t.Error("the root itself, trailing separators")
	}
	if posix.isWithin("/srv/nz/.claude", "/srv/nz/.CLAUDE/x.md") {
		t.Error("posix is case-sensitive")
	}
	insensitive := flavour{sep: '/', caseInsensitive: true}
	if !insensitive.isWithin("/Users/nz/.claude", "/users/NZ/.Claude/x.md") {
		t.Error("macOS is case-insensitive")
	}
	if !win32.isWithin(`C:\Users\Wendel\.claude`, `c:\users\wendel\.CLAUDE\features\x`) {
		t.Error("windows is case-insensitive")
	}
	if !win32.isWithin(`C:\Users\Wendel\.claude`, `\\?\C:\Users\Wendel\.claude\features`) {
		t.Error(`the \\?\ prefix is the same location`)
	}
	if win32.isWithin(`C:\Users\Wendel\.claude`, `D:\elsewhere\x`) || win32.isWithin(`C:\Users\Wendel\.claude`, `C:\Users\Wendel\.claude-evil\x`) {
		t.Error("another drive, a sibling prefix")
	}
}

func resolveOf(env targetEnv, input, cwd string) (target, *refusal) {
	return env.resolveTarget(input, cwd)
}

func TestResolveTargetOnPosix(t *testing.T) {
	env := memEnv(posix, posixTree, nil)
	root := "/srv/nz/.claude"
	cwd := root + "/features"
	cases := []struct{ input, dir, slug, bulk string }{
		{"design-pipeline-epic", root + "/features/design-pipeline-epic", "design-pipeline", root + "/features/design-pipeline-epic/design-pipeline.bulk.md"},
		{root + "/features/design-pipeline-epic/", root + "/features/design-pipeline-epic", "design-pipeline", root + "/features/design-pipeline-epic/design-pipeline.bulk.md"},
		{"design-pipeline-epic/design-pipeline.epic.md", root + "/features/design-pipeline-epic", "design-pipeline", root + "/features/design-pipeline-epic/design-pipeline.bulk.md"},
		{"design-pipeline-epic/design-pipeline.bulk.md", root + "/features/design-pipeline-epic", "design-pipeline", root + "/features/design-pipeline-epic/design-pipeline.bulk.md"},
		{"alone", root + "/features/alone", "alone", root + "/features/alone/alone.bulk.md"},
		{`design-pipeline-epic\design-pipeline.epic.md`, root + "/features/design-pipeline-epic", "design-pipeline", root + "/features/design-pipeline-epic/design-pipeline.bulk.md"},
	}
	for _, c := range cases {
		got, ref := resolveOf(env, c.input, cwd)
		if ref != nil || got.dir != c.dir || got.slug != c.slug || got.bulkPath != c.bulk {
			t.Errorf("%q: %+v %+v", c.input, got, ref)
		}
	}
	if got, _ := resolveOf(env, "design-pipeline-epic", cwd); got.epicPath != root+"/features/design-pipeline-epic/design-pipeline.epic.md" {
		t.Errorf("epic path %q", got.epicPath)
	}
	if got, _ := resolveOf(env, "alone", cwd); got.epicPath != "" {
		t.Errorf("a feature alone has no epic: %q", got.epicPath)
	}
	for input, kind := range map[string]string{
		"":                                       "usage",
		"   ":                                    "usage",
		"nope":                                   "usage",
		"better-bulkman/better-bulkman.story.md": "usage",
		"/srv/other":                             "outside",
		"../../../other/secrets.md":              "outside",
		"../..":                                  "outside",
	} {
		_, ref := resolveOf(env, input, cwd)
		if ref == nil || ref.kind != kind {
			t.Errorf("%q: %+v, want %s", input, ref, kind)
		}
	}
	if _, ref := resolveOf(env, "x", "/srv/other"); ref == nil || ref.kind != "outside" || !strings.HasPrefix(ref.message, "no Claude project found from /srv/other") {
		t.Errorf("no project: %+v", ref)
	}
}

func TestResolveTargetFollowsSymlinksBeforeJudgingTheBoundary(t *testing.T) {
	env := memEnv(posix, posixTree, map[string]string{"/srv/nz/.claude/features/link": "/srv/other"})
	_, ref := resolveOf(env, "link", "/srv/nz/.claude/features")
	if ref == nil || ref.kind != "outside" || !strings.Contains(ref.message, "resolves to /srv/other, outside the current Claude project /srv/nz/.claude") {
		t.Errorf("%+v", ref)
	}
	_, ref = resolveOf(env, "link/secrets.md", "/srv/nz/.claude/features")
	if ref == nil || ref.kind != "outside" {
		t.Errorf("%+v", ref)
	}
	inside := memEnv(posix, posixTree, map[string]string{"/srv/nz/.claude/features/short": "/srv/nz/.claude/features/alone"})
	got, ref := resolveOf(inside, "short", "/srv/nz/.claude/features")
	if ref != nil || got.dir != "/srv/nz/.claude/features/alone" {
		t.Errorf("%+v %+v", got, ref)
	}
}

func TestResolveTargetOnWindows(t *testing.T) {
	env := memEnv(win32, winTree, nil)
	root := `C:\Users\Wendel\.claude`
	cwd := root + `\features`
	for _, input := range []string{
		`design-pipeline-epic`, `design-pipeline-epic\design-pipeline.epic.md`, `design-pipeline-epic/design-pipeline.epic.md`,
		root + `\features\design-pipeline-epic`, `c:\users\wendel\.CLAUDE\features\design-pipeline-epic\`,
		`\\?\C:\Users\Wendel\.claude\features\design-pipeline-epic`,
	} {
		got, ref := resolveOf(env, input, cwd)
		if ref != nil || !strings.EqualFold(got.dir, root+`\features\design-pipeline-epic`) || got.slug != "design-pipeline" {
			t.Errorf("%q: %+v %+v", input, got, ref)
		}
	}
	for _, input := range []string{`D:\elsewhere\secrets.md`, `..\..\..\..`, `\\?\D:\elsewhere`} {
		if _, ref := resolveOf(env, input, cwd); ref == nil || ref.kind != "outside" {
			t.Errorf("%q: %+v", input, ref)
		}
	}
}

func TestBulkPathOfAFolderWithTwoEpicsTakesTheFirstInByteOrder(t *testing.T) {
	env := memEnv(posix, []string{"/p/CLAUDE.md", "/p/f/b.epic.md", "/p/f/a.epic.md", "/p/f/B.epic.md"}, nil)
	got, ref := resolveOf(env, "f", "/p")
	if ref != nil || got.slug != "B" {
		t.Errorf("%+v %+v", got, ref)
	}
}
