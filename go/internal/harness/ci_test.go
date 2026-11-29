package harness

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Scenario of reference: `gh` is the test binary itself; TestMain answers as gh when GO_WANT_HELPER_PROCESS is set,
// printing the fixture GH_FIXTURE, or the stderr line GH_STDERR, and exiting with GH_EXIT.

func TestMain(m *testing.M) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") == "1" {
		if os.Getenv("FAKE_SCRIPT") != "" {
			os.Exit(fakeScripted())
		}
		os.Exit(fakeGh())
	}
	os.Exit(m.Run())
}

func fakeGh() int {
	if record := os.Getenv("GH_RECORD"); record != "" {
		cwd, _ := os.Getwd()
		text := strings.Join(os.Args[1:], " ") + "\n" + cwd + "\n" + os.Getenv("GH_PROMPT_DISABLED") + "\n"
		_ = os.WriteFile(record, []byte(text), 0o644)
	}
	if fixture := os.Getenv("GH_FIXTURE"); fixture != "" {
		data, err := os.ReadFile(fixture)
		if err != nil {
			os.Stderr.WriteString(err.Error() + "\n")
			return 9
		}
		os.Stdout.Write(data)
	}
	if line := os.Getenv("GH_STDERR"); line != "" {
		os.Stderr.WriteString(line + "\n\n")
	}
	if os.Getenv("GH_EXIT") != "" {
		return 1
	}
	return 0
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	path, err := filepath.Abs(filepath.Join("testdata", "gh", name))
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func ghReading(t *testing.T, env ...string) (CIReading, error, string) {
	t.Helper()
	dir := t.TempDir()
	record := filepath.Join(t.TempDir(), "record")
	ci := GitHubCI{Gh: os.Args[0], Env: append([]string{"GO_WANT_HELPER_PROCESS=1", "GH_RECORD=" + record}, env...)}
	reading, err := ci.Read(dir, "epic/x")
	rec, _ := os.ReadFile(record)
	return reading, err, string(rec)
}

func TestGitHubCIRunsGhPrViewWithoutShellAndPrompt(t *testing.T) {
	_, err, rec := ghReading(t, "GH_FIXTURE="+fixture(t, "open.json"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(rec, "\n")
	if lines[0] != "pr view epic/x --json number,state,headRefOid,statusCheckRollup" || lines[2] != "1" {
		t.Fatalf("%q", rec)
	}
	if got, _ := filepath.EvalSymlinks(lines[1]); got == "" {
		t.Fatalf("no working directory: %q", rec)
	}
}

func TestGitHubCIMapsChecksAndContexts(t *testing.T) {
	reading, err, _ := ghReading(t, "GH_FIXTURE="+fixture(t, "open.json"))
	if err != nil {
		t.Fatal(err)
	}
	want := CIReading{Head: "0123456789abcdef0123456789abcdef01234567", Jobs: []CIJob{
		{"ci / build", CIPass}, {"lint", CIPass}, {"ci / skipped", CIPass}, {"ci / neutral", CIPass},
		{"ci / failure", CIFail}, {"ci / cancelled", CIFail}, {"ci / timed", CIFail}, {"ci / action", CIFail}, {"ci / startup", CIFail}, {"ci / stale", CIFail},
		{"ci / running", CIPending}, {"ci / queued", CIPending},
		{"ci / odd conclusion", CIFail}, {"ci / odd status", CIFail},
		{"deploy/ok", CIPass}, {"deploy/pending", CIPending}, {"deploy/expected", CIPending}, {"deploy/failure", CIFail}, {"deploy/error", CIFail}, {"deploy/odd", CIFail},
		{"mystery", CIFail},
	}}
	if !reflect.DeepEqual(reading, want) {
		t.Fatalf("got  %+v\nwant %+v", reading, want)
	}
}

func TestGitHubCIEmptyRollupIsNoJob(t *testing.T) {
	reading, err, _ := ghReading(t, "GH_FIXTURE="+fixture(t, "empty.json"))
	if err != nil || len(reading.Jobs) != 0 || reading.Head == "" {
		t.Fatalf("%+v %v", reading, err)
	}
}

func TestGitHubCIErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		env  []string
		want string
	}{
		{"gh failure keeps the last stderr line", []string{"GH_STDERR=first\nno pull requests found for branch \"epic/x\"", "GH_EXIT=1"}, `no pull requests found for branch "epic/x"`},
		{"pull request not open", []string{"GH_FIXTURE=" + fixture(t, "merged.json")}, "no open pull request (MERGED #7)"},
		{"undecodable output", []string{"GH_FIXTURE=" + fixture(t, "garbage.json")}, "unexpected gh output"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err, _ := ghReading(t, tc.env...)
			if err == nil || err.Error() != tc.want {
				t.Fatalf("%v, want %q", err, tc.want)
			}
		})
	}
}

func TestGitHubCIWithoutGhOnPath(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	_, err := GitHubCI{}.Read(t.TempDir(), "epic/x")
	if err == nil || err.Error() != "gh not found" {
		t.Fatalf("%v", err)
	}
}
