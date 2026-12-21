// Command build — the build tooling of module go: `build` writes go/bin/, `check` compares it with the sources.
//
// Design: features/frontmatter/__done/frontmatter-go/frontmatter-go.design.md
// Requirements: R-GOFOUNDATION-02, R-GOFOUNDATION-03, R-GOFOUNDATION-04, R-GOFOUNDATION-61, R-GOFOUNDATION-62, R-GOFOUNDATION-63
//
// Design: features/agent-iteration-3/version-key/version-key.design.md
// Requirements: R-VERSIONKEY-02, R-VERSIONKEY-03, R-VERSIONKEY-04
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/robusta-build/rb-compound/go/internal/platform"
)

const (
	launcherExe    = "rbc.exe"
	launcherScript = "rbc"
	recordName     = "fingerprint.txt"
)

type compileFunc func(pkg, goos, goarch, out, ldflags string) error

// tagFunc gives the last reachable version tag of the repository holding goDir; false without one.
type tagFunc func(goDir string) (string, bool)

const versionVar = "github.com/robusta-build/rb-compound/go/internal/rbcversion.version"

func gitTag(goDir string) (string, bool) {
	out, err := exec.Command("git", "-C", goDir, "describe", "--tags", "--abbrev=0", "--match", "v[0-9]*").Output()
	tag := strings.TrimSpace(string(out))
	return tag, err == nil && tag != ""
}

func sha(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// binFiles lists the seven files of go/bin/ other than the record, in record order.
func binFiles() []string {
	var names []string
	for _, p := range platform.Targets() {
		names = append(names, p.FileName())
	}
	return append(names, launcherExe, launcherScript)
}

func excluded(rel string) bool {
	if strings.HasPrefix(rel, "bin/") || strings.HasSuffix(rel, "_test.go") || strings.HasSuffix(rel, ".md") {
		return true
	}
	for _, seg := range strings.Split(rel, "/") {
		if seg == "testdata" {
			return true
		}
	}
	return false
}

// listSources returns the tracked or untracked non-ignored files under goDir, relative to it, minus the excluded ones.
func listSources(goDir string) ([]string, error) {
	cmd := exec.Command("git", "-C", goDir, "ls-files", "--cached", "--others", "--exclude-standard", "-z")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %w", err)
	}
	var files []string
	for _, rel := range strings.Split(string(out), "\x00") {
		if rel == "" || excluded(rel) {
			continue
		}
		if _, err := os.Stat(filepath.Join(goDir, rel)); err != nil {
			continue
		}
		files = append(files, rel)
	}
	return files, nil
}

func sourcesFingerprint(goDir string, files []string) (string, error) {
	sorted := append([]string(nil), files...)
	sort.Strings(sorted)
	var sb strings.Builder
	for _, rel := range sorted {
		content, err := os.ReadFile(filepath.Join(goDir, rel))
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&sb, "%s %s\n", rel, sha([]byte(content)))
	}
	return sha([]byte(sb.String())), nil
}

func currentFingerprint(goDir string) (string, error) {
	files, err := listSources(goDir)
	if err != nil {
		return "", err
	}
	return sourcesFingerprint(goDir, files)
}

func goCompiler(goDir string) compileFunc {
	return func(pkg, goos, goarch, out, ldflags string) error {
		cmd := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-ldflags", ldflags, "-o", out, pkg)
		cmd.Dir = goDir
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS="+goos, "GOARCH="+goarch)
		if msg, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(msg)))
		}
		return nil
	}
}

// build writes the seven files of go/bin/, then the record last.
func build(goDir string, compile compileFunc, tag tagFunc, stdout io.Writer) error {
	fp, err := currentFingerprint(goDir)
	if err != nil {
		return err
	}
	bin := filepath.Join(goDir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		return err
	}
	ldflags := "-s -w -buildid= -X main.sources=" + fp
	rbcFlags := ldflags
	if t, ok := tag(goDir); ok {
		rbcFlags += " -X " + versionVar + "=" + strings.TrimPrefix(t, "v")
	}
	type step struct {
		name, pkg, goos, goarch, ldflags string
	}
	var steps []step
	for _, p := range platform.Targets() {
		steps = append(steps, step{p.FileName(), "./cmd/rbc", p.OS, p.Arch, rbcFlags})
	}
	steps = append(steps, step{launcherExe, "./cmd/launch", "windows", "amd64", ldflags})
	for _, s := range steps {
		out := filepath.Join(bin, s.name)
		if err := compile(s.pkg, s.goos, s.goarch, out, s.ldflags); err != nil {
			return fmt.Errorf("%s: %w", s.name, err)
		}
		if err := os.Chmod(out, 0o755); err != nil {
			return fmt.Errorf("%s: %w", s.name, err)
		}
		fmt.Fprintln(stdout, "wrote go/bin/"+s.name)
	}
	script, err := os.ReadFile(filepath.Join(goDir, "cmd", "launch", "rbc.sh"))
	if err != nil {
		return fmt.Errorf("%s: %w", launcherScript, err)
	}
	entry := filepath.Join(bin, launcherScript)
	if err := os.WriteFile(entry, script, 0o755); err != nil {
		return fmt.Errorf("%s: %w", launcherScript, err)
	}
	if err := os.Chmod(entry, 0o755); err != nil {
		return fmt.Errorf("%s: %w", launcherScript, err)
	}
	fmt.Fprintln(stdout, "wrote go/bin/"+launcherScript)

	var rec strings.Builder
	fmt.Fprintf(&rec, "%s  sources\n", fp)
	for _, name := range binFiles() {
		content, err := os.ReadFile(filepath.Join(bin, name))
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		fmt.Fprintf(&rec, "%s  %s\n", sha(content), name)
	}
	if err := os.WriteFile(filepath.Join(bin, recordName), []byte(rec.String()), 0o644); err != nil {
		return fmt.Errorf("%s: %w", recordName, err)
	}
	fmt.Fprintln(stdout, "wrote go/bin/"+recordName)
	return nil
}

func gitShow(root, path string) ([]byte, bool) {
	out, err := exec.Command("git", "-C", root, "show", "HEAD:"+path).Output()
	return out, err == nil
}

// check compares the record and the files of go/bin/ in HEAD with the working-tree sources.
func check(root string, stdout, stderr io.Writer) int {
	if err := exec.Command("git", "-C", root, "rev-parse", "--verify", "-q", "HEAD").Run(); err != nil {
		fmt.Fprintln(stderr, "check: HEAD unreadable")
		return 4
	}
	raw, ok := gitShow(root, "go/bin/"+recordName)
	if !ok {
		fmt.Fprintln(stdout, recordName+": absent in HEAD")
		return 3
	}
	recorded := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		if len(line) > 66 {
			recorded[line[66:]] = line[:64]
		}
	}
	working, err := currentFingerprint(filepath.Join(root, "go"))
	if err != nil {
		fmt.Fprintln(stderr, "check:", err)
		return 4
	}
	diffs := 0
	report := func(format string, a ...any) {
		diffs++
		fmt.Fprintf(stdout, format+"\n", a...)
	}
	if recorded["sources"] != working {
		report("sources: committed %s, working tree %s", recorded["sources"], working)
	}
	for _, name := range binFiles() {
		want, listed := recorded[name]
		if !listed {
			report("%s: missing from %s", name, recordName)
			continue
		}
		blob, ok := gitShow(root, "go/bin/"+name)
		if !ok {
			report("%s: absent in HEAD", name)
		} else if got := sha(blob); got != want {
			report("%s: committed %s, recorded %s", name, got, want)
		}
	}
	if diffs > 0 {
		return 3
	}
	return 0
}

func repoRoot(dir string) (string, bool) {
	cmd := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel")
	out, err := cmd.Output()
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(out)), true
}

func run(args []string, dir string, stdout, stderr io.Writer) int {
	if len(args) != 1 || (args[0] != "build" && args[0] != "check") {
		fmt.Fprintln(stderr, "usage: go run ./cmd/build build|check")
		return 1
	}
	root, ok := repoRoot(dir)
	if !ok {
		fmt.Fprintln(stderr, "build: not inside a git repository")
		return 1
	}
	goDir := filepath.Join(root, "go")
	if args[0] == "check" {
		return check(root, stdout, stderr)
	}
	if err := build(goDir, goCompiler(goDir), gitTag, stdout); err != nil {
		fmt.Fprintln(stderr, "build:", err)
		return 4
	}
	return 0
}

func main() {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "build:", err)
		os.Exit(4)
	}
	os.Exit(run(os.Args[1:], dir, os.Stdout, os.Stderr))
}
