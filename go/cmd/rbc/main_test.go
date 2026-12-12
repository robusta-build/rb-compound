package main

import (
	"bytes"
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

// The hook replay: the built executable spawned directly, no shell,
// from a path holding a space and an accent.
func TestVersionRunsFromAPathWithSpaceAndAccent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "plugin é espace")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "rbc-test")
	build := exec.Command("go", "build", "-ldflags", "-X main.sources=abcdef0123456789 -X github.com/robusta-build/rb-compound/go/internal/rbcversion.version=0.1.0-rc.3", "-o", exe, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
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
	if code != 0 || out.String() != "0.6.0\n" {
		t.Errorf("code %d, out %q", code, out.String())
	}
}
