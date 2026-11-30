package harness

import (
	"reflect"
	"strings"
	"testing"
)

const (
	glVersionOK  = `{"version":"17.7.1","revision":"abc"}`
	glVersionOld = `{"version":"17.6.2-ee","revision":"abc"}`
	glProject    = `{"id":1,"only_allow_merge_if_pipeline_succeeds":true}`
	glProjectOff = `{"id":1,"only_allow_merge_if_pipeline_succeeds":false}`
	glProtNoOne  = `{"name":"develop","push_access_levels":[{"access_level":0,"access_level_description":"No one"}],"merge_access_levels":[{"access_level":30}]}`
	glProtMaint  = `{"name":"develop","push_access_levels":[{"access_level":0},{"access_level":40}]}`
	glVersion    = "api version"
	glProjPath   = "api projects/:id"
	glProtPath   = "api projects/:id/protected_branches/develop"
)

func glForge(cli fakeCLI) GitLabForge { return GitLabForge{Glab: cli.Path, Env: cli.Env} }

func glRules(version, project, protection scriptRule) []scriptRule {
	version.Match, project.Match, protection.Match = glVersion, glProjPath, glProtPath
	return []scriptRule{protection, version, project}
}

func TestGitLabSettingsAllInPlaceListsNothing(t *testing.T) {
	cli := newFakeCLI(t, glRules(ok("", glVersionOK), ok("", glProject), ok("", glProtNoOne))...)
	if got := glForge(cli).Settings(t.TempDir()); len(got) != 0 {
		t.Fatalf("%v", settingLines(got))
	}
	for _, c := range cli.Calls() {
		if c[3] != "1" || strings.Contains(c[0], "--method") {
			t.Errorf("not read only or prompts enabled: %v", c)
		}
	}
}

func TestGitLabSettingsMissing(t *testing.T) {
	cli := newFakeCLI(t, glRules(ok("", glVersionOld), ok("", glProjectOff), ok("", glProtMaint))...)
	want := []string{"version: missing 17.6.2-ee, need 17.7", "pipelines-must-succeed: missing", "admins: missing"}
	if got := settingLines(glForge(cli).Settings(t.TempDir())); !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
}

func TestGitLabSettingsOrder(t *testing.T) {
	cli := newFakeCLI(t, glRules(ok("", glVersionOld), ok("", glProjectOff), failing("", "404 Not Found"))...)
	want := []string{"version: missing 17.6.2-ee, need 17.7", "protected-branch: missing", "pipelines-must-succeed: missing", "admins: missing"}
	if got := settingLines(glForge(cli).Settings(t.TempDir())); !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
}

func TestGitLabSettingsVersionComparesMajorAndMinor(t *testing.T) {
	for version, passes := range map[string]bool{"17.7.0": true, "17.10.1": true, "18.0.0": true, "17.6.9": false, "16.11.3": false} {
		cli := newFakeCLI(t, glRules(ok("", `{"version":"`+version+`"}`), ok("", glProject), ok("", glProtNoOne))...)
		got := glForge(cli).Settings(t.TempDir())
		if (len(got) == 0) != passes {
			t.Errorf("%s: %v", version, settingLines(got))
		}
	}
}

func TestGitLabSettingsUnreadable(t *testing.T) {
	cli := newFakeCLI(t, glRules(ok("", "garbage"), failing("", "glab: 403 Forbidden"), failing("", "glab: 403 Forbidden"))...)
	want := []string{
		"version: unreadable unexpected glab output", "protected-branch: unreadable glab: 403 Forbidden",
		"pipelines-must-succeed: unreadable glab: 403 Forbidden", "admins: unreadable glab: 403 Forbidden",
	}
	if got := settingLines(glForge(cli).Settings(t.TempDir())); !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
}

func TestGitLabSettingsWithoutGlabEveryLineIsUnreadable(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	got := settingLines(GitLabForge{}.Settings(t.TempDir()))
	if len(got) != 4 {
		t.Fatalf("%v", got)
	}
	for _, line := range got {
		if !strings.HasSuffix(line, ": unreadable glab not found") {
			t.Errorf("%q", line)
		}
	}
}

const glList = `[{"iid":7,"web_url":"https://gitlab.com/o/r/-/merge_requests/7","target_branch":"develop","sha":"abc","detailed_merge_status":"ci_still_running","merge_when_pipeline_succeeds":true,"title":"x"}]`

func TestGitLabOpenPullRequestsEscapesTheBranch(t *testing.T) {
	cli := newFakeCLI(t, ok("merge_requests?", glList))
	got, err := glForge(cli).OpenPullRequests(t.TempDir(), "epic/harness")
	want := []PullRequest{{Number: 7, Base: "develop", Head: "abc", Mergeable: "ci_still_running", AutoMerge: true, URL: "https://gitlab.com/o/r/-/merge_requests/7"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v %v", got, err)
	}
	if a := cli.Args()[0]; a != "api projects/:id/merge_requests?source_branch=epic%2Fharness&state=opened" {
		t.Fatalf("%q", a)
	}
}

func TestGitLabCreateOpensWithoutPush(t *testing.T) {
	cli := newFakeCLI(t, ok("mr create", "Creating merge request for epic/x into develop in o/r\n\n!12 Epic\nhttps://gitlab.com/o/r/-/merge_requests/12\n"))
	got, err := glForge(cli).CreatePullRequest(t.TempDir(), "epic/x", "Epic", "Epic: a\nHead: b")
	if err != nil || got.Number != 12 || got.URL != "https://gitlab.com/o/r/-/merge_requests/12" || got.Base != "develop" {
		t.Fatalf("%+v %v", got, err)
	}
	want := "mr create --source-branch epic/x --target-branch develop --title Epic --description Epic: a\\nHead: b --yes"
	if a := cli.Args(); len(a) != 1 || a[0] != want || strings.Contains(a[0], "--push") {
		t.Fatalf("%q", a)
	}
}

func TestGitLabWritesCarryTheDesignedCommands(t *testing.T) {
	cli := newFakeCLI(t, ok("api", ""))
	g := glForge(cli)
	if err := g.EnableAutoMerge(t.TempDir(), 5, "abc"); err != nil {
		t.Fatal(err)
	}
	if err := g.DisableAutoMerge(t.TempDir(), 5); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"api --method PUT projects/:id/merge_requests/5/merge -f merge_when_pipeline_succeeds=true -f sha=abc",
		"api --method POST projects/:id/merge_requests/5/cancel_merge_when_pipeline_succeeds",
	}
	if got := cli.Args(); !reflect.DeepEqual(got, want) {
		t.Fatalf("%q", got)
	}
	for _, c := range cli.Calls() {
		if c[3] != "1" {
			t.Errorf("prompts not disabled: %v", c)
		}
	}
}

func TestGitLabErrors(t *testing.T) {
	g := func(rule scriptRule) GitLabForge { return glForge(newFakeCLI(t, rule)) }
	if _, err := g(failing("merge_requests", "first\nglab: 500 boom")).OpenPullRequests(t.TempDir(), "b"); err == nil || err.Error() != "glab: 500 boom" {
		t.Errorf("stderr line: %v", err)
	}
	if _, err := g(ok("merge_requests", "garbage")).OpenPullRequests(t.TempDir(), "b"); err == nil || err.Error() != "unexpected glab output" {
		t.Errorf("garbage: %v", err)
	}
	if _, err := g(ok("mr create", "nothing useful")).CreatePullRequest(t.TempDir(), "b", "t", "x"); err == nil || err.Error() != "unexpected glab output" {
		t.Errorf("no url: %v", err)
	}
	t.Setenv("PATH", t.TempDir())
	if err := (GitLabForge{}).DisableAutoMerge(t.TempDir(), 1); err == nil || err.Error() != "glab not found" {
		t.Errorf("not found: %v", err)
	}
}
