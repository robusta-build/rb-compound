package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/frontmattercmd"
)

func TestVersionPrintsOSArchVersionAndTwelveHexOfTheFingerprint(t *testing.T) {
	sources = "0123456789abcdef0123"
	out := &bytes.Buffer{}
	code := versionCommand{}.Run(nil, cli.Stdio{Out: out, Err: &bytes.Buffer{}})
	want := "rbc " + runtime.GOOS + "/" + runtime.GOARCH + " 0.0.0-dev 0123456789ab\n"
	if code != 0 || out.String() != want {
		t.Errorf("code %d, out %q, want %q", code, out.String(), want)
	}
}

func buildExecutable(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "plugin é espace")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "rbc-test")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	build := exec.Command("go", "build", "-ldflags", "-X main.sources=abcdef0123456789 -X github.com/robusta-build/rb-compound/go/internal/rbcversion.version=0.1.0-rc.3", "-o", exe, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	return exe
}

// The hook replay: the built executable spawned directly, no shell,
// from a path holding a space and an accent.
func TestVersionRunsFromAPathWithSpaceAndAccent(t *testing.T) {
	exe := buildExecutable(t)
	got, err := exec.Command(exe, "version").Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(got), " 0.1.0-rc.3 abcdef012345\n") {
		t.Errorf("got %q", got)
	}
	if err := exec.Command(exe).Run(); err == nil {
		t.Error("no subcommand must fail")
	} else if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 1 {
		t.Errorf("got %v", err)
	}
}

func TestFrontmatterWithoutCommandPrintsItsUsageOnStderrAndExits1(t *testing.T) {
	out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
	code := frontmattercmd.Command{}.Run(nil, cli.Stdio{Out: out, Err: errOut})
	if code != 1 || out.Len() != 0 || !strings.Contains(errOut.String(), "usage: rbc frontmatter migrate") {
		t.Errorf("code %d, out %q, err %q", code, out.String(), errOut.String())
	}
}

func registered(name string) bool {
	for _, c := range commands() {
		if c.Name() == name {
			return true
		}
	}
	return false
}

func TestFrontmatterIsRegisteredAfterVersion(t *testing.T) {
	cmds := commands()
	if len(cmds) < 2 || cmds[0].Name() != "version" || cmds[1].Name() != "frontmatter" {
		t.Errorf("got %v", cmds)
	}
}

func TestHookIsRegistered(t *testing.T) {
	if !registered("hook") {
		t.Error("hook is not registered")
	}
}

func TestBulkerIsRegisteredAfterFrontmatterAndRunsItsHelp(t *testing.T) {
	index := map[string]int{}
	for i, c := range commands() {
		index[c.Name()] = i
	}
	b, ok := index["bulker"]
	if !ok || b < index["frontmatter"] {
		t.Fatalf("bulker must be registered after frontmatter: %v", index)
	}
	out := &bytes.Buffer{}
	code := cli.Dispatch(commands(), []string{"bulker", "--version"}, cli.Stdio{Out: out, Err: &bytes.Buffer{}})
	if code != 0 || out.String() != "0.7.0\n" {
		t.Errorf("code %d, out %q", code, out.String())
	}
}

func TestHookAuditFlagJournalsAndPrintsNothing(t *testing.T) {
	project, data := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(project, "rbc.yaml"), []byte("audit: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_PLUGIN_DATA", data)
	event, _ := json.Marshal(map[string]any{"hook_event_name": "Stop", "cwd": project, "session_id": "s"})
	var out, errOut bytes.Buffer
	code := hookCommand{}.Run([]string{"--audit"}, cli.Stdio{In: strings.NewReader(string(event)), Out: &out, Err: &errOut})
	files, _ := filepath.Glob(filepath.Join(data, "rbc-audit", "*.jsonl"))
	if code != 0 || out.Len() != 0 || errOut.Len() != 0 || len(files) != 1 {
		t.Fatalf("%d %q %q %v", code, out.String(), errOut.String(), files)
	}
}

func TestHooksJsonRegistersTheAuditAsync(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "hooks", "hooks.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Hooks map[string][]struct {
			Matcher string
			Hooks   []struct {
				Args  []string
				Async bool
			}
		}
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for event, matcher := range map[string]string{"UserPromptSubmit": "", "PostToolUse": "Agent|SendMessage|AskUserQuestion|Edit|Write|MultiEdit|Bash|PowerShell", "Notification": "permission_prompt", "Stop": ""} {
		found := false
		for _, e := range doc.Hooks[event] {
			for _, h := range e.Hooks {
				if strings.Join(h.Args, " ") == "hook --audit" && h.Async && e.Matcher == matcher {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("%s: audit entry missing", event)
		}
	}
	if n := len(doc.Hooks["Stop"]); n != 2 {
		t.Errorf("Stop has %d entries", n)
	}
}
