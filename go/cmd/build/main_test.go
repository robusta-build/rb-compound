package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	full := append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"}, args...)
	cmd := exec.Command("git", full...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func put(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// newRepo is a git repository holding go/ with two sources and one committed commit.
func newRepo(t *testing.T) (root, goDir string) {
	t.Helper()
	root = t.TempDir()
	goDir = filepath.Join(root, "go")
	git(t, root, "init", "-q")
	put(t, filepath.Join(goDir, "go.mod"), "module x\n")
	put(t, filepath.Join(goDir, "cmd/launch/rbc.sh"), "#!/bin/sh\n")
	put(t, filepath.Join(goDir, "main.go"), "package main\n")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-q", "-m", "sources")
	return root, goDir
}

func stubCompile(pkg, goos, goarch, out, ldflags string) error {
	return os.WriteFile(out, []byte(pkg+goos+goarch+ldflags), 0o644)
}

func TestFingerprintIgnoresBinTestsTestdataAndMarkdown(t *testing.T) {
	_, goDir := newRepo(t)
	base, _ := fingerprintOf(t, goDir)
	for _, p := range []string{"bin/x", "a_test.go", "pkg/testdata/f", "README.md", "pkg/notes.md"} {
		put(t, filepath.Join(goDir, p), "noise")
	}
	again, _ := fingerprintOf(t, goDir)
	if base != again {
		t.Errorf("ignored files changed the fingerprint")
	}
	put(t, filepath.Join(goDir, "main.go"), "package main // changed\n")
	changed, _ := fingerprintOf(t, goDir)
	if changed == base {
		t.Errorf("a source change left the fingerprint unchanged")
	}
}

func TestFingerprintCountsUntrackedFilesButNotIgnoredOnes(t *testing.T) {
	root, goDir := newRepo(t)
	base, _ := fingerprintOf(t, goDir)
	put(t, filepath.Join(root, ".gitignore"), "go/skipped.go\n")
	put(t, filepath.Join(goDir, "skipped.go"), "x")
	if got, _ := fingerprintOf(t, goDir); got != base {
		t.Errorf("ignored file counted")
	}
	put(t, filepath.Join(goDir, "new.go"), "x")
	if got, _ := fingerprintOf(t, goDir); got == base {
		t.Errorf("untracked file not counted")
	}
}

func fingerprintOf(t *testing.T, goDir string) (string, error) {
	t.Helper()
	files, err := listSources(goDir)
	if err != nil {
		t.Fatal(err)
	}
	fp, err := sourcesFingerprint(goDir, files)
	if err != nil {
		t.Fatal(err)
	}
	return fp, nil
}

func TestBuildWritesSevenFilesThenTheFingerprintLast(t *testing.T) {
	_, goDir := newRepo(t)
	var out bytes.Buffer
	if err := build(goDir, stubCompile, noTag, &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 8 || !strings.HasSuffix(lines[7], "fingerprint.txt") {
		t.Fatalf("stdout %q", out.String())
	}
	for _, name := range binFiles() {
		info, err := os.Stat(filepath.Join(goDir, "bin", name))
		if err != nil || info.Mode().Perm() != 0o755 {
			t.Errorf("%s: %v %v", name, info, err)
		}
	}
	record, _ := os.ReadFile(filepath.Join(goDir, "bin", "fingerprint.txt"))
	if got := strings.Count(string(record), "\n"); got != 8 {
		t.Errorf("record has %d lines:\n%s", got, record)
	}
	if !strings.HasPrefix(strings.Split(string(record), "\n")[0][66:], "sources") {
		t.Errorf("first line %q", record)
	}
}

func TestBuildFailureNamesTheTargetAndNeverWritesTheFingerprint(t *testing.T) {
	_, goDir := newRepo(t)
	failing := func(pkg, goos, goarch, out, ldflags string) error {
		if goos == "linux" {
			return errors.New("boom")
		}
		return stubCompile(pkg, goos, goarch, out, ldflags)
	}
	err := build(goDir, failing, noTag, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "rbc-linux-amd64") {
		t.Fatalf("err %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(goDir, "bin", "fingerprint.txt")); statErr == nil {
		t.Error("fingerprint.txt written after a failure")
	}
}

func TestBuildTwiceOnTheSameSourcesGivesTheSameBytes(t *testing.T) {
	_, goDir := newRepo(t)
	read := func() string {
		if err := build(goDir, stubCompile, noTag, &bytes.Buffer{}); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(filepath.Join(goDir, "bin", "fingerprint.txt"))
		return string(b)
	}
	if a, b := read(), read(); a != b {
		t.Errorf("records differ")
	}
}

func commitBuild(t *testing.T, root, goDir string) {
	t.Helper()
	if err := build(goDir, stubCompile, noTag, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	git(t, root, "add", "-A")
	git(t, root, "commit", "-q", "-m", "build")
}

func runCheck(root string) (int, string) {
	var out, errb bytes.Buffer
	code := check(root, &out, &errb)
	return code, out.String() + errb.String()
}

func TestCheckInSyncExits0(t *testing.T) {
	root, goDir := newRepo(t)
	commitBuild(t, root, goDir)
	if code, out := runCheck(root); code != 0 {
		t.Errorf("code %d, %s", code, out)
	}
}

func TestCheckSourcesModifiedWithoutRebuildExits3(t *testing.T) {
	root, goDir := newRepo(t)
	commitBuild(t, root, goDir)
	put(t, filepath.Join(goDir, "main.go"), "package main // edited\n")
	code, out := runCheck(root)
	if code != 3 || !strings.Contains(out, "sources: committed ") || !strings.Contains(out, ", working tree ") {
		t.Errorf("code %d, %s", code, out)
	}
}

func TestCheckBuildNotCommittedExits3EvenWhenTheWorkingTreeIsInSync(t *testing.T) {
	root, goDir := newRepo(t)
	if err := build(goDir, stubCompile, noTag, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	code, out := runCheck(root)
	if code != 3 || !strings.Contains(out, "fingerprint.txt: absent in HEAD") {
		t.Errorf("code %d, %s", code, out)
	}
}

func TestCheckCommittedBinaryDifferingFromItsRecordExits3(t *testing.T) {
	root, goDir := newRepo(t)
	commitBuild(t, root, goDir)
	put(t, filepath.Join(goDir, "bin", "rbc-linux-amd64"), "tampered")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-q", "-m", "tamper")
	code, out := runCheck(root)
	if code != 3 || !strings.Contains(out, "rbc-linux-amd64: committed ") || !strings.Contains(out, ", recorded ") {
		t.Errorf("code %d, %s", code, out)
	}
}

func TestRunUsage(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run(nil, t.TempDir(), &out, &errb); code != 1 {
		t.Errorf("code %d", code)
	}
	if code := run([]string{"check"}, t.TempDir(), &out, &errb); code != 1 {
		t.Errorf("outside a repository: code %d", code)
	}
}

func noTag(string) (string, bool) { return "", false }

func TestBuildInjectsTheTagWithoutItsVInTheRbcExecutablesOnly(t *testing.T) {
	_, goDir := newRepo(t)
	tag := func(string) (string, bool) { return "v0.1.0-rc.3", true }
	if err := build(goDir, stubCompile, tag, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	const flag = "-X github.com/robusta-build/rb-compound/go/internal/rbcversion.version=0.1.0-rc.3"
	exe, _ := os.ReadFile(filepath.Join(goDir, "bin", "rbc-linux-amd64"))
	if !strings.Contains(string(exe), flag) {
		t.Errorf("rbc executable: %s", exe)
	}
	launcher, _ := os.ReadFile(filepath.Join(goDir, "bin", "rbc.exe"))
	if strings.Contains(string(launcher), "rbcversion") {
		t.Errorf("launcher: %s", launcher)
	}
}

func TestBuildWithoutATagInjectsNothingAndSucceeds(t *testing.T) {
	_, goDir := newRepo(t)
	if err := build(goDir, stubCompile, noTag, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	exe, _ := os.ReadFile(filepath.Join(goDir, "bin", "rbc-linux-amd64"))
	if strings.Contains(string(exe), "rbcversion") {
		t.Errorf("%s", exe)
	}
}

func TestGitTagReadsTheLastReachableTagWhateverTheCommitsAfterIt(t *testing.T) {
	root, goDir := newRepo(t)
	if _, ok := gitTag(goDir); ok {
		t.Error("tag found in a repository without tags")
	}
	git(t, root, "tag", "v0.1.0-rc.3")
	put(t, filepath.Join(goDir, "main.go"), "package main // more\n")
	git(t, root, "commit", "-q", "-am", "more")
	put(t, filepath.Join(goDir, "main.go"), "package main // again\n")
	git(t, root, "commit", "-q", "-am", "again")
	if got, ok := gitTag(goDir); !ok || got != "v0.1.0-rc.3" {
		t.Errorf("got %q %v", got, ok)
	}
}
