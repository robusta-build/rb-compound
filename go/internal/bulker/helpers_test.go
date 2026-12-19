package bulker_test

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/bulker"
	"github.com/robusta-build/rb-compound/go/internal/cli"
)

const today = "2026-08-08"

var (
	markdown = []bulker.Form{bulker.FormMarkdown}
	yamlOnly = []bulker.Form{bulker.FormYAML}
	twoForms = []bulker.Form{bulker.FormYAML, bulker.FormMarkdown}
)

// newProject is an empty project: a CLAUDE.md and a features folder, under the real path of a temp dir.
func newProject(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "CLAUDE.md"), "# temp project\n")
	return root
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func copyDir(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, path)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(to, rel), 0o755)
		}
		write(t, filepath.Join(to, rel), read(t, path))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// snapshot maps every file under dir to its bytes.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(dir, path)
			files[filepath.ToSlash(rel)] = read(t, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func names(files map[string]string) []string {
	var out []string
	for name := range files {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

type result struct {
	out, err string
	code     int
}

func runCLI(root string, args ...string) result {
	var out, errb bytes.Buffer
	code := bulker.Command{Cwd: root, Today: today}.Run(args, cli.Stdio{In: strings.NewReader(""), Out: &out, Err: &errb})
	return result{out.String(), errb.String(), code}
}

func scrub(root, s string) string { return strings.ReplaceAll(s, root, "<ROOT>") }

func mtime(t *testing.T, path string) time.Time {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.ModTime()
}

func golden(t *testing.T, parts ...string) string {
	t.Helper()
	return read(t, filepath.Join(append([]string{"testdata"}, parts...)...))
}

func eq(t *testing.T, what, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s differs\n--- got\n%s\n--- want\n%s", what, got, want)
	}
}
