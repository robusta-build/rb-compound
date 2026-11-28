package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const stubTarget = "#!/bin/sh\necho \"stub $0 $*\"\nexit 5\n"

func writeFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func TestLaunchRunsTheTargetOfTheDeclaredArchitectureNextToItself(t *testing.T) {
	dir := t.TempDir()
	self := filepath.Join(dir, "rb-compound.exe")
	writeFile(t, filepath.Join(dir, "rb-compound-windows-amd64.exe"), stubTarget, 0o755)
	writeFile(t, filepath.Join(dir, "rb-compound-windows-arm64.exe"), "#!/bin/sh\nexit 9\n", 0o755)
	out, errb := &bytes.Buffer{}, &bytes.Buffer{}
	code := launch(self, "AMD64", []string{"version", "x"}, strings.NewReader(""), out, errb)
	if code != 5 {
		t.Errorf("code %d, stderr %q", code, errb.String())
	}
	if !strings.HasSuffix(strings.TrimSpace(out.String()), "version x") {
		t.Errorf("out %q", out.String())
	}
}

func TestLaunchNoTargetForTheArchitectureExits127NamingIt(t *testing.T) {
	errb := &bytes.Buffer{}
	code := launch(filepath.Join(t.TempDir(), "rb-compound.exe"), "x86", nil, strings.NewReader(""), &bytes.Buffer{}, errb)
	if code != 127 || !strings.Contains(errb.String(), "windows/x86") {
		t.Errorf("code %d, stderr %q", code, errb.String())
	}
}

func TestLaunchTargetFileMissingExits127(t *testing.T) {
	errb := &bytes.Buffer{}
	code := launch(filepath.Join(t.TempDir(), "rb-compound.exe"), "ARM64", nil, strings.NewReader(""), &bytes.Buffer{}, errb)
	if code != 127 || !strings.Contains(errb.String(), "rb-compound-windows-arm64.exe") {
		t.Errorf("code %d, stderr %q", code, errb.String())
	}
}

func TestLaunchTargetWithoutExecutePermissionExits126NamingTheFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "rb-compound-windows-amd64.exe"), stubTarget, 0o644)
	errb := &bytes.Buffer{}
	code := launch(filepath.Join(dir, "rb-compound.exe"), "AMD64", nil, strings.NewReader(""), &bytes.Buffer{}, errb)
	if code != 126 || !strings.Contains(errb.String(), "rb-compound-windows-amd64.exe: execute permission missing") {
		t.Errorf("code %d, stderr %q", code, errb.String())
	}
}

// The sh entry replayed with a stubbed uname and stub targets, from a path
// holding a space and an accent.
func runEntry(t *testing.T, dir, osName, arch string, args ...string) (int, string, string) {
	t.Helper()
	stubs := t.TempDir()
	writeFile(t, filepath.Join(stubs, "uname"),
		"#!/bin/sh\ncase \"$1\" in -s) echo \"$STUB_OS\";; -m) echo \"$STUB_ARCH\";; esac\n", 0o755)
	cmd := exec.Command(filepath.Join(dir, "rb-compound"), args...)
	cmd.Env = []string{"PATH=" + stubs + ":/usr/bin:/bin", "STUB_OS=" + osName, "STUB_ARCH=" + arch}
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return code, out.String(), errb.String()
}

func pluginDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "plugin é espace", "go", "bin")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	script, err := os.ReadFile("rb-compound.sh")
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "rb-compound"), string(script), 0o755)
	return dir
}

func TestShEntrySelectsEachUnixPlatformAndPassesArgs(t *testing.T) {
	cases := []struct{ os, arch, target string }{
		{"Darwin", "x86_64", "rb-compound-darwin-amd64"},
		{"Darwin", "arm64", "rb-compound-darwin-arm64"},
		{"Linux", "x86_64", "rb-compound-linux-amd64"},
	}
	for _, c := range cases {
		dir := pluginDir(t)
		writeFile(t, filepath.Join(dir, c.target), stubTarget, 0o755)
		code, out, errb := runEntry(t, dir, c.os, c.arch, "version", "a b")
		if code != 5 || !strings.HasSuffix(strings.TrimSpace(out), c.target+" version a b") {
			t.Errorf("%s/%s: code %d, out %q, err %q", c.os, c.arch, code, out, errb)
		}
	}
}

func TestShEntryLinuxAarch64Exits127NamingOSAndArch(t *testing.T) {
	code, _, errb := runEntry(t, pluginDir(t), "Linux", "aarch64")
	if code != 127 || strings.TrimSpace(errb) != "rb-compound: no executable for Linux/aarch64" {
		t.Errorf("code %d, stderr %q", code, errb)
	}
}

func TestShEntryTargetWithoutExecutePermissionExits126NamingTheFile(t *testing.T) {
	dir := pluginDir(t)
	writeFile(t, filepath.Join(dir, "rb-compound-linux-amd64"), stubTarget, 0o644)
	code, _, errb := runEntry(t, dir, "Linux", "x86_64")
	if code != 126 || !strings.Contains(errb, "rb-compound-linux-amd64: execute permission missing") {
		t.Errorf("code %d, stderr %q", code, errb)
	}
}

func TestShEntryTargetMissingExits127(t *testing.T) {
	code, _, errb := runEntry(t, pluginDir(t), "Darwin", "arm64")
	if code != 127 || !strings.Contains(errb, "rb-compound-darwin-arm64") {
		t.Errorf("code %d, stderr %q", code, errb)
	}
}
