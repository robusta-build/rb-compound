package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const harborEpic = "---\nepic: crane-watch\ninfix: CRANE_WATCH\n---\n# Epic : Watch the cranes\n\n## Context\n\nThe harbor.\n\nIts cranes.\n\n" +
	"## Open Questions & Gaps\n\n- OQ-CRANE_WATCH-1: Which crane first?\n- Answer:\n"

const harborStory = "---\nrbc: 0.1.0-rc.2\ninfix: CRANE_FEED\n---\n# Story\n\n## Open Questions & Gaps\n\n" +
	"- OQ-CRANE_FEED-3: Which feed wins on a tie?\n- Proposition: The newest,\n  then the closest.\n- Answer:\n"

func answered(text string) string {
	return strings.ReplaceAll(text, "- Answer:", "- Answer: done")
}

// harbor is a project of one epic, features/crane-watch, holding files.
func harbor(t *testing.T, files map[string]string) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	place(t, filepath.Join(root, "CLAUDE.md"), "# harbor\n")
	for name, content := range files {
		place(t, filepath.Join(root, "features", "crane-watch", name), content)
	}
	return root
}

func place(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// treeOf lists every path under root with its mode, its last write and its bytes.
func treeOf(t *testing.T, root string) string {
	t.Helper()
	var out strings.Builder
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		out.WriteString(path + " " + info.Mode().String() + " " + info.ModTime().String() + "\n")
		if !d.IsDir() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			out.Write(data)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func exitCode(t *testing.T, err error) int {
	t.Helper()
	if err == nil {
		return 0
	}
	exit, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatal(err)
	}
	return exit.ExitCode()
}

type shownReport struct {
	Version  int
	ExitCode int
	Bulk     struct{ Path, Action string }
	BulkYaml struct{ Path, Action string }
	Pending  []struct {
		Key          *string
		Head, Source string
	}
	Unparsable []struct {
		Path   string
		Line   int
		Reason string
	}
	Warnings []string
}

func TestBulkerShowOnTheBuiltExecutable(t *testing.T) {
	exe := buildExecutable(t)
	const target = "features/crane-watch"

	run := func(root string, args ...string) (string, string, int) {
		cmd := exec.Command(exe, append([]string{"bulker"}, args...)...)
		cmd.Dir = root
		var out, errOut bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errOut
		code := exitCode(t, cmd.Run())
		return out.String(), errOut.String(), code
	}
	show := func(t *testing.T, root string) (string, shownReport) {
		t.Helper()
		before := treeOf(t, root)
		out, errOut, code := run(root, "show", target)
		if after := treeOf(t, root); after != before {
			t.Errorf("the project changed\n%s\nwas\n%s", after, before)
		}
		var report shownReport
		if err := json.Unmarshal([]byte(errOut), &report); err != nil || code != 0 {
			t.Fatalf("exit %d, %v\n%s", code, err, errOut)
		}
		if report.Version != 2 || report.ExitCode != 0 || report.Bulk.Action != "none" || report.BulkYaml.Action != "none" {
			t.Errorf("report %s", errOut)
		}
		return out, report
	}
	gathered := func(t *testing.T, root string) string {
		t.Helper()
		if out, errOut, code := run(root, target, "--yaml"); code != 0 {
			t.Fatalf("exit %d\n%s%s", code, out, errOut)
		}
		written, err := os.ReadFile(filepath.Join(root, target, "crane-watch.bulk.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		return string(written)
	}

	t.Run("the bytes of a gathering", func(t *testing.T) {
		root := harbor(t, map[string]string{"crane-watch.epic.md": harborEpic, "crane-feed/crane-feed.story.md": harborStory})
		out, report := show(t, root)
		if want := gathered(t, root); out != want || !strings.HasPrefix(out, "rbc: 0.1.0-rc.3\n") {
			t.Errorf("got\n%s\nwant\n%s", out, want)
		}
		if len(report.Pending) != 2 || report.BulkYaml.Path != filepath.Join(root, target, "crane-watch.bulk.yaml") {
			t.Errorf("%+v", report)
		}
	})

	t.Run("an epic with nothing pending", func(t *testing.T) {
		root := harbor(t, map[string]string{"crane-watch.epic.md": answered(harborEpic), "crane-feed/crane-feed.story.md": answered(harborStory)})
		out, report := show(t, root)
		want := "rbc: 0.1.0-rc.3\nepic: \"crane-watch\"\ninfix: \"CRANE_WATCH\"\ntitle: \"Watch the cranes\"\ncontext: |-\n  The harbor.\n\n  Its cranes.\nquestions: []\n"
		if out != want || len(report.Pending) != 0 {
			t.Errorf("got\n%s\n%+v", out, report)
		}
	})

	t.Run("a document that cannot be read", func(t *testing.T) {
		root := harbor(t, map[string]string{"crane-watch.epic.md": harborEpic, "crane-feed/crane-feed.story.md": harborStory,
			"crane-dock/crane-dock.story.md": "# S\n\n## Open Questions & Gaps\n\n- OQ-CRANE_DOCK-1: Where?\n- Verdict: red\n- Answer:\n"})
		out, report := show(t, root)
		if len(report.Unparsable) != 1 || report.Unparsable[0].Path != filepath.Join(root, target, "crane-dock", "crane-dock.story.md") || report.Unparsable[0].Line < 1 || report.Unparsable[0].Reason == "" {
			t.Errorf("%+v", report)
		}
		if want := gathered(t, root); out != want || strings.Count(out, "  - source: ") != 2 {
			t.Errorf("got\n%s\nwant\n%s", out, want)
		}
	})

	t.Run("a question without a key", func(t *testing.T) {
		root := harbor(t, map[string]string{"crane-watch.epic.md": harborEpic, "crane-feed/crane-feed.story.md": harborStory + "\n- Gap 2: keyless\n- Answer:\n"})
		out, report := show(t, root)
		if len(report.Pending) != 3 || report.Pending[2].Key != nil || report.Pending[2].Head != "Gap 2: keyless" || len(report.Warnings) != 1 {
			t.Errorf("%+v", report)
		}
		if want := gathered(t, root); out != want || strings.Contains(out, "keyless") {
			t.Errorf("got\n%s\nwant\n%s", out, want)
		}
	})

	t.Run("a refused call", func(t *testing.T) {
		root := harbor(t, map[string]string{"crane-watch.epic.md": harborEpic})
		outside := t.TempDir()
		before := treeOf(t, root)
		for _, c := range []struct {
			cause string
			code  int
			args  []string
		}{
			{"show takes no option, got --help\n", 1, []string{"show", target, "--help"}},
			{"show needs a target\n", 1, []string{"show"}},
			{"target not found: features/nope\n", 1, []string{"show", "features/nope"}},
			{outside + " resolves to ", 2, []string{"show", outside}},
		} {
			out, errOut, code := run(root, c.args...)
			if code != c.code || out != "" || !strings.HasPrefix(errOut, c.cause) {
				t.Errorf("%v: exit %d, stdout %q, stderr %q", c.args, code, out, errOut)
			}
		}
		if after := treeOf(t, root); after != before {
			t.Errorf("the project changed\n%s", after)
		}
	})

	t.Run("a stdout that fails", func(t *testing.T) {
		root := harbor(t, map[string]string{"crane-watch.epic.md": harborEpic})
		readOnly, err := os.Open(os.DevNull)
		if err != nil {
			t.Fatal(err)
		}
		defer readOnly.Close()
		reader, noReader, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer noReader.Close()
		reader.Close()
		for name, stdout := range map[string]*os.File{"open for reading only": readOnly, "a pipe without its reader": noReader} {
			cmd := exec.Command(exe, "bulker", "show", target)
			cmd.Dir = root
			var errOut bytes.Buffer
			cmd.Stdout, cmd.Stderr = stdout, &errOut
			code := exitCode(t, cmd.Run())
			if code != 4 || !strings.HasPrefix(errOut.String(), "cannot write the bulk to stdout: ") || strings.Count(errOut.String(), "\n") != 1 {
				t.Errorf("%s: exit %d, stderr %q", name, code, errOut.String())
			}
		}
	})

	t.Run("a stderr without its reader", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("no SIGPIPE to ignore")
		}
		root := harbor(t, map[string]string{"crane-watch.epic.md": harborEpic})
		reader, noReader, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer noReader.Close()
		reader.Close()
		cmd := exec.Command(exe, "bulker", "show", target)
		cmd.Dir = root
		var out bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, noReader
		if code := exitCode(t, cmd.Run()); code != 0 || out.Len() == 0 {
			t.Errorf("exit %d, stdout %q", code, out.String())
		}
	})
}
