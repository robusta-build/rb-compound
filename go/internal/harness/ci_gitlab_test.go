package harness

import (
	"reflect"
	"strings"
	"testing"
)

const (
	mrListOpen   = `[{"iid":7,"state":"opened","sha":"mrsha"}]`
	mrListMerged = `[{"iid":7,"state":"merged","sha":"mrsha"}]`
	mrNoPipeline = `{"iid":7,"state":"opened","sha":"mrsha","head_pipeline":null}`
	mrPipeline   = `{"iid":7,"state":"opened","sha":"mrsha","head_pipeline":{"id":99,"sha":"pipesha","status":"running"}}`
	glJobsPages  = `[{"name":"build","stage":"test","status":"success","allow_failure":false},{"name":"lint","stage":"test","status":"failed","allow_failure":true}]` +
		`[{"name":"e2e","stage":"verify","status":"manual","allow_failure":true},{"name":"deploy","stage":"verify","status":"manual","allow_failure":false},{"name":"skip","stage":"verify","status":"skipped"}]` + "\n" +
		`[{"name":"unit","stage":"test","status":"failed","allow_failure":false},{"name":"cancel","stage":"test","status":"canceled"},{"name":"wait","stage":"test","status":"waiting_for_resource"}]` +
		`[{"name":"a","stage":"s","status":"created"},{"name":"b","stage":"s","status":"pending"},{"name":"c","stage":"s","status":"running"},{"name":"d","stage":"s","status":"preparing"},{"name":"e","stage":"s","status":"scheduled"},{"name":"odd","stage":"s","status":"surprise"}]`
	mrListPath = "merge_requests?source_branch=epic%2Fx&target_branch=develop&order_by=created_at&sort=desc&per_page=1"
)

func glCI(cli fakeCLI) GitLabCI { return GitLabCI{Glab: cli.Path, Env: cli.Env} }

func TestGitLabCIMapsTheJobsOfTheHeadPipeline(t *testing.T) {
	cli := newFakeCLI(t, ok(mrListPath, mrListOpen), ok("pipelines/99/jobs", glJobsPages), ok("merge_requests/7", mrPipeline))
	reading, err := glCI(cli).Read(t.TempDir(), "epic/x")
	want := CIReading{Head: "pipesha", Jobs: []CIJob{
		{"test / build", CIPass}, {"test / lint", CIPass}, {"verify / e2e", CIPass}, {"verify / deploy", CIPending}, {"verify / skip", CIPass},
		{"test / unit", CIFail}, {"test / cancel", CIFail}, {"test / wait", CIPending},
		{"s / a", CIPending}, {"s / b", CIPending}, {"s / c", CIPending}, {"s / d", CIPending}, {"s / e", CIPending}, {"s / odd", CIFail},
	}}
	if err != nil || !reflect.DeepEqual(reading, want) {
		t.Fatalf("got  %+v %v\nwant %+v", reading, err, want)
	}
}

func TestGitLabCICommands(t *testing.T) {
	cli := newFakeCLI(t, ok(mrListPath, mrListOpen), ok("pipelines/99/jobs", "[]"), ok("merge_requests/7", mrPipeline))
	if _, err := glCI(cli).Read(t.TempDir(), "epic/x"); err != nil {
		t.Fatal(err)
	}
	args := cli.Args()
	want := []string{"api " + "projects/:id/" + mrListPath, "api projects/:id/merge_requests/7", "api --paginate projects/:id/pipelines/99/jobs"}
	if len(args) != 3 || args[0] != want[0] || args[1] != want[1] || !strings.HasPrefix(args[2], want[2]) {
		t.Fatalf("%q", args)
	}
	for _, c := range cli.Calls() {
		if c[3] != "1" || strings.Contains(c[0], "--method") {
			t.Errorf("%v", c)
		}
	}
}

func TestGitLabCIWithoutHeadPipelineHasNoJob(t *testing.T) {
	cli := newFakeCLI(t, ok(mrListPath, mrListOpen), ok("merge_requests/7", mrNoPipeline))
	reading, err := glCI(cli).Read(t.TempDir(), "epic/x")
	if err != nil || reading.Head != "mrsha" || len(reading.Jobs) != 0 {
		t.Fatalf("%+v %v", reading, err)
	}
	if len(cli.Args()) != 2 {
		t.Fatalf("jobs read without a pipeline: %q", cli.Args())
	}
}

func TestGitLabCIErrors(t *testing.T) {
	for _, tc := range []struct {
		name  string
		rules []scriptRule
		want  string
	}{
		{"no merge request", []scriptRule{ok(mrListPath, "[]")}, "no merge request found for branch epic/x"},
		{"merged", []scriptRule{ok(mrListPath, mrListMerged)}, "no open pull request (MERGED #7)"},
		{"list failure keeps the last stderr line", []scriptRule{failing("merge_requests", "first\nglab: 401 Unauthorized")}, "glab: 401 Unauthorized"},
		{"undecodable list", []scriptRule{ok(mrListPath, "garbage")}, "unexpected glab output"},
		{"undecodable merge request", []scriptRule{ok("merge_requests/7", "garbage"), ok(mrListPath, mrListOpen)}, "unexpected glab output"},
		{"undecodable jobs", []scriptRule{ok("jobs", "garbage"), ok("merge_requests/7", mrPipeline), ok(mrListPath, mrListOpen)}, "unexpected glab output"},
		{"jobs failure", []scriptRule{failing("jobs", "glab: 500"), ok("merge_requests/7", mrPipeline), ok(mrListPath, mrListOpen)}, "glab: 500"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := glCI(newFakeCLI(t, tc.rules...)).Read(t.TempDir(), "epic/x")
			if err == nil || err.Error() != tc.want {
				t.Fatalf("%v, want %q", err, tc.want)
			}
		})
	}
}

func TestGitLabCIWithoutGlabOnPath(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := (GitLabCI{}).Read(t.TempDir(), "epic/x"); err == nil || err.Error() != "glab not found" {
		t.Fatalf("%v", err)
	}
}
