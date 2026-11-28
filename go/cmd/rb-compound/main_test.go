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
)

func TestVersionPrintsOSArchAndTwelveHexOfTheFingerprint(t *testing.T) {
	sources = "0123456789abcdef0123"
	out := &bytes.Buffer{}
	code := versionCommand{}.Run(nil, cli.Stdio{Out: out, Err: &bytes.Buffer{}})
	want := "rb-compound " + runtime.GOOS + "/" + runtime.GOARCH + " 0123456789ab\n"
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
	exe := filepath.Join(dir, "rb-compound-test")
	build := exec.Command("go", "build", "-ldflags", "-X main.sources=abcdef0123456789", "-o", exe, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	got, err := exec.Command(exe, "version").Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(got), " abcdef012345\n") {
		t.Errorf("got %q", got)
	}
	if err := exec.Command(exe).Run(); err == nil {
		t.Error("no subcommand must fail")
	} else if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 1 {
		t.Errorf("got %v", err)
	}
}

func TestFrontmatterPrintsItsUsageOnStderrAndExits1(t *testing.T) {
	for _, tc := range []struct {
		args []string
		err  string
	}{
		{nil, "usage: rb-compound frontmatter <command>\nno command in this version\n"},
		{[]string{"migrate"}, "rb-compound frontmatter: unknown command \"migrate\"\nusage: rb-compound frontmatter <command>\nno command in this version\n"},
	} {
		out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
		code := frontmatterCommand{}.Run(tc.args, cli.Stdio{Out: out, Err: errOut})
		if code != 1 || out.Len() != 0 || errOut.String() != tc.err {
			t.Errorf("%v: code %d, out %q, err %q", tc.args, code, out.String(), errOut.String())
		}
	}
}

func TestFrontmatterIsRegisteredAfterVersion(t *testing.T) {
	names := []string{}
	for _, c := range commands() {
		names = append(names, c.Name())
	}
	if strings.Join(names, ",") != "version,frontmatter" {
		t.Errorf("got %v", names)
	}
}
