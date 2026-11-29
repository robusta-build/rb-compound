package hook

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robusta-build/rb-compound/go/internal/cli"
)

type nodeCase struct {
	Name  string            `json:"name"`
	Skill string            `json:"skill"`
	Env   map[string]string `json:"env"`
	Stdin string            `json:"stdin"`
	Draw  float64           `json:"draw"`
}

type golden struct {
	Exit   int    `json:"exit"`
	Stdout string `json:"stdout"`
}

const (
	wantHeader = "rb-compound:compound-routine is loaded below; do not load it again with the Skill tool."
	absentMsg  = "rb-compound is the free version, for noncommercial use. Commercial license: https://robusta.build"
)

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// pluginWith builds a plugin folder whose path holds a space and an accent.
func pluginWith(t *testing.T, skill []byte) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "plugin é espace")
	if skill != nil {
		dir := filepath.Join(root, "skills", "compound-routine")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), skill, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func envOf(m map[string]string) Env {
	return func(key string) (string, bool) { v, ok := m[key]; return v, ok }
}

func fixedDraw(v float64) Draw { return func() float64 { return v } }

func deps(env Env, executable func() (string, error), draw Draw) Deps {
	return Deps{Env: env, Executable: executable, Draw: draw}
}

func noExecutable() (string, error) { return "", errors.New("unknown") }

func runHook(root, stdin string, env map[string]string, draw Draw) (int, string, string) {
	e := map[string]string{"CLAUDE_PLUGIN_ROOT": root}
	for k, v := range env {
		e[k] = v
	}
	out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
	code := Run(cli.Stdio{In: strings.NewReader(stdin), Out: out, Err: errOut}, deps(envOf(e), noExecutable, draw))
	return code, out.String(), errOut.String()
}

func parse(t *testing.T, s string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("not JSON: %q: %v", s, err)
	}
	return v
}

// Parity with hooks/session-start.mjs: the outputs captured from Node, compared as parsed JSON.
func TestParityWithTheCapturedNodeOutputs(t *testing.T) {
	var cases []nodeCase
	if err := json.Unmarshal(mustRead(t, "testdata/cases.json"), &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			var want golden
			if err := json.Unmarshal(mustRead(t, "testdata/golden/"+c.Name+".json"), &want); err != nil {
				t.Fatal(err)
			}
			var skill []byte
			if c.Skill != "missing" {
				skill = mustRead(t, "testdata/skills/"+c.Skill+".md")
				if c.Name == "crlf" && !bytes.Contains(skill, []byte("\r\n")) {
					t.Fatal("fixture crlf.md holds no CRLF: check the eol rule of .gitattributes")
				}
			}
			root := pluginWith(t, skill)
			code, out, errOut := runHook(root, c.Stdin, c.Env, fixedDraw(c.Draw))
			if code != want.Exit {
				t.Fatalf("exit %d, want %d (stderr %q)", code, want.Exit, errOut)
			}
			if code != 0 {
				if out != "" || !strings.HasPrefix(errOut, "rb-compound hook: ") || !strings.Contains(errOut, "skills/compound-routine/SKILL.md") && !strings.Contains(errOut, "context of") {
					t.Errorf("out %q, stderr %q", out, errOut)
				}
				return
			}
			if errOut != "" || !strings.HasSuffix(out, "\n") || strings.HasPrefix(out, "\uFEFF") {
				t.Errorf("stderr %q, out %q", errOut, out)
			}
			got := parse(t, strings.ReplaceAll(out, strings.ReplaceAll(root, `\`, `\\`), "@ROOT@"))
			if !equalJSON(got, parse(t, want.Stdout)) {
				t.Errorf("got  %s\nwant %s", out, want.Stdout)
			}
		})
	}
}

func equalJSON(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return bytes.Equal(x, y)
}

func TestFailureMessagesNameTheFileAndTheCount(t *testing.T) {
	_, _, errOut := runHook(pluginWith(t, nil), "", nil, fixedDraw(0.5))
	if !strings.HasPrefix(errOut, "rb-compound hook: cannot read skills/compound-routine/SKILL.md: ") {
		t.Errorf("got %q", errOut)
	}
	_, _, errOut = runHook(pluginWith(t, []byte("---\nname: x\n")), "", nil, fixedDraw(0.5))
	if errOut != "rb-compound hook: the front matter of skills/compound-routine/SKILL.md is never closed\n" {
		t.Errorf("got %q", errOut)
	}
	body := strings.Repeat("é", 10001-len(wantHeader)-1)
	_, _, errOut = runHook(pluginWith(t, []byte(body)), "", nil, fixedDraw(0.5))
	want := "rb-compound hook: context of 10001 characters exceeds 10000; compound-routine loads by its description\n"
	if errOut != want {
		t.Errorf("got %q", errOut)
	}
}

func TestTheRealSkillIsUnderTheCap(t *testing.T) {
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runHook(root, "", nil, fixedDraw(0.5))
	if code != 0 || errOut != "" || !strings.Contains(out, wantHeader) {
		t.Errorf("code %d, stderr %q", code, errOut)
	}
}

func TestRootComesFromTheVariableElseFromTheExecutable(t *testing.T) {
	other := pluginWith(t, []byte("OTHER ${CLAUDE_PLUGIN_ROOT}\n"))
	code, out, _ := runHook(other, "", nil, fixedDraw(0.5))
	var o struct {
		H struct {
			C string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	json.Unmarshal([]byte(out), &o)
	if code != 0 || o.H.C != wantHeader+"\nOTHER "+other+"\n" {
		t.Errorf("code %d, context %q", code, o.H.C)
	}

	real := pluginWith(t, []byte("FROM EXE ${CLAUDE_PLUGIN_ROOT}\n"))
	bin := filepath.Join(real, "go", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(bin, "rb-compound")
	os.WriteFile(exe, nil, 0o755)
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(exe, link); err != nil {
		t.Skip("no symlink")
	}
	for _, value := range []string{"", "unset"} {
		env := map[string]string{}
		if value == "" {
			env["CLAUDE_PLUGIN_ROOT"] = ""
		}
		out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
		resolved, _ := filepath.EvalSymlinks(real)
		code := Run(cli.Stdio{In: strings.NewReader(""), Out: out, Err: errOut}, deps(envOf(env), func() (string, error) { return link, nil }, fixedDraw(0.5)))
		if code != 0 || !strings.Contains(out.String(), "FROM EXE "+resolved) {
			t.Errorf("%q: code %d, out %q, err %q", value, code, out, errOut)
		}
	}
}

func TestUnknownPluginFolderFails(t *testing.T) {
	out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
	code := Run(cli.Stdio{In: strings.NewReader(""), Out: out, Err: errOut}, deps(envOf(nil), noExecutable, fixedDraw(0)))
	if code != 1 || out.Len() != 0 || errOut.String() != "rb-compound hook: cannot locate the plugin folder: unknown\n" {
		t.Errorf("code %d, out %q, err %q", code, out, errOut)
	}
}

func TestHTMLCharactersAreNotEscaped(t *testing.T) {
	_, out, _ := runHook(pluginWith(t, []byte("<a> & <b>\n")), "", nil, fixedDraw(0.5))
	if !strings.Contains(out, "<a> & <b>") {
		t.Errorf("got %q", out)
	}
}

func TestTerminalStdinIsNeverRead(t *testing.T) {
	dev, err := os.Open(os.DevNull)
	if err != nil {
		t.Skip(err)
	}
	defer dev.Close()
	out := &bytes.Buffer{}
	Run(cli.Stdio{In: dev, Out: out, Err: &bytes.Buffer{}}, deps(envOf(map[string]string{"CLAUDE_PLUGIN_ROOT": pluginWith(t, []byte("x\n"))}), noExecutable, fixedDraw(0)))
	if strings.Contains(out.String(), "systemMessage") {
		t.Errorf("got %q", out)
	}
}

func TestAPipedStdinIsRead(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	w.WriteString(`{"source":"startup"}`)
	w.Close()
	out := &bytes.Buffer{}
	Run(cli.Stdio{In: r, Out: out, Err: &bytes.Buffer{}}, deps(envOf(map[string]string{"CLAUDE_PLUGIN_ROOT": pluginWith(t, []byte("x\n"))}), noExecutable, fixedDraw(0)))
	if !strings.Contains(out.String(), absentMsg) {
		t.Errorf("got %q", out)
	}
}

func TestDrawThreshold(t *testing.T) {
	root := pluginWith(t, []byte("x\n"))
	_, out, _ := runHook(root, `{"source":"startup"}`, nil, fixedDraw(1.0/40))
	if strings.Contains(out, "systemMessage") {
		t.Error("draw equal to 1/40 must not remind")
	}
	_, out, _ = runHook(root, `{"source":"startup"}`, nil, fixedDraw(1.0/40-1e-9))
	if !strings.Contains(out, "systemMessage") {
		t.Error("draw just below 1/40 must remind")
	}
}

func TestDrawIsCalledOnlyWhenEveryOtherConditionHolds(t *testing.T) {
	root := pluginWith(t, []byte("x\n"))
	calls := 0
	draw := func() float64 { calls++; return 0.5 }
	runHook(root, `{"source":"clear"}`, nil, draw)
	runHook(root, `{"source":"startup"}`, map[string]string{"CI": "true"}, draw)
	runHook(root, `{"source":"startup"}`, map[string]string{"CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER": "RBC-12345-ABCDE-6789Z-T"}, draw)
	if calls != 0 {
		t.Fatalf("draw called %d times", calls)
	}
	runHook(root, `{"source":"startup"}`, nil, draw)
	if calls != 1 {
		t.Errorf("draw called %d times", calls)
	}
}

func TestAPanicOnTheReminderPathChangesNothingElse(t *testing.T) {
	root := pluginWith(t, []byte("x ${CLAUDE_PLUGIN_ROOT}\n"))
	boom := func() float64 { panic("draw") }
	code, out, errOut := runHook(root, `{"source":"startup"}`, nil, boom)
	_, clean, _ := runHook(root, `{"source":"clear"}`, nil, fixedDraw(0))
	if code != 0 || errOut != "" || out != clean {
		t.Errorf("code %d, err %q, out %q, want %q", code, errOut, out, clean)
	}
}

func TestTwoCallsGiveTheSameOutput(t *testing.T) {
	root := pluginWith(t, []byte("x\n"))
	_, a, _ := runHook(root, `{"source":"startup"}`, nil, fixedDraw(0))
	_, b, _ := runHook(root, `{"source":"startup"}`, nil, fixedDraw(0))
	if a != b {
		t.Errorf("%q != %q", a, b)
	}
}
