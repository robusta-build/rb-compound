package harness

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

const (
	ghRepoOn  = `{"allow_auto_merge":true,"name":"r"}`
	ghRepoOff = `{"allow_auto_merge":false}`
	ghProtOK  = `{"required_pull_request_reviews":{"required_approving_review_count":0},"required_status_checks":{"strict":true,"contexts":["ci / test"],"checks":[]},"enforce_admins":{"enabled":true}}`
	ghProtNew = `{"required_pull_request_reviews":{},"required_status_checks":{"contexts":[],"checks":[{"context":"ci / test"}]},"enforce_admins":{"enabled":true}}`
	ghProtBad = `{"required_status_checks":{"contexts":[],"checks":[]},"enforce_admins":{"enabled":false}}`
	protPath  = "api repos/{owner}/{repo}/branches/develop/protection"
	repoPath  = "api repos/{owner}/{repo}"
)

func ghForge(cli fakeCLI) GitHubForge { return GitHubForge{Gh: cli.Path, Env: cli.Env} }

func settingLines(settings []ForgeSetting) []string {
	var out []string
	for _, s := range settings {
		out = append(out, s.Line())
	}
	return out
}

func TestGitHubSettingsAllInPlaceListsNothing(t *testing.T) {
	for _, protection := range []string{ghProtOK, ghProtNew} {
		cli := newFakeCLI(t, ok(protPath, protection), ok(repoPath, ghRepoOn))
		if got := ghForge(cli).Settings(t.TempDir()); len(got) != 0 {
			t.Fatalf("%v", settingLines(got))
		}
	}
}

func TestGitHubSettingsReadOnlyThroughGhApi(t *testing.T) {
	cli := newFakeCLI(t, ok(protPath, ghProtOK), ok(repoPath, ghRepoOn))
	dir := t.TempDir()
	ghForge(cli).Settings(dir)
	args := cli.Args()
	if strings.Join(args, "|") != repoPath+"|"+protPath {
		t.Fatalf("%v", args)
	}
	for _, c := range cli.Calls() {
		if c[2] != "1" {
			t.Errorf("prompts not disabled: %v", c)
		}
		if strings.Contains(c[0], "--method") || strings.Contains(c[0], "-X") {
			t.Errorf("write call: %v", c)
		}
	}
}

func TestGitHubSettingsMissing(t *testing.T) {
	cli := newFakeCLI(t, ok(protPath, ghProtBad), ok(repoPath, ghRepoOff))
	want := []string{"auto-merge: missing", "protected-branch: missing", "required-checks: missing", "admins: missing"}
	if got := settingLines(ghForge(cli).Settings(t.TempDir())); !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
}

func TestGitHubSettingsWithoutProtectionOrWithRulesetsAloneAreMissing(t *testing.T) {
	cli := newFakeCLI(t, failing(protPath, "gh: Branch not protected (HTTP 404)"), ok(repoPath, ghRepoOn))
	want := []string{"protected-branch: missing", "required-checks: missing", "admins: missing"}
	if got := settingLines(ghForge(cli).Settings(t.TempDir())); !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
}

func TestGitHubSettingsUnreadable(t *testing.T) {
	cli := newFakeCLI(t, failing(protPath, "gh: Resource not accessible (HTTP 403)"), ok(repoPath, `{"name":"r"}`))
	want := []string{
		"auto-merge: unreadable allow_auto_merge absent",
		"protected-branch: unreadable gh: Resource not accessible (HTTP 403)",
		"required-checks: unreadable gh: Resource not accessible (HTTP 403)",
		"admins: unreadable gh: Resource not accessible (HTTP 403)",
	}
	if got := settingLines(ghForge(cli).Settings(t.TempDir())); !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
}

func TestGitHubSettingsUndecodableOutputIsUnreadable(t *testing.T) {
	cli := newFakeCLI(t, ok(protPath, "garbage"), ok(repoPath, "garbage"))
	want := []string{
		"auto-merge: unreadable unexpected gh output", "protected-branch: unreadable unexpected gh output",
		"required-checks: unreadable unexpected gh output", "admins: unreadable unexpected gh output",
	}
	if got := settingLines(ghForge(cli).Settings(t.TempDir())); !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
}

func TestGitHubSettingsWithoutGhEveryLineIsUnreadable(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	want := []string{
		"auto-merge: unreadable gh not found", "protected-branch: unreadable gh not found",
		"required-checks: unreadable gh not found", "admins: unreadable gh not found",
	}
	if got := settingLines(GitHubForge{}.Settings(t.TempDir())); !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
}

const ghList = `[{"number":7,"url":"https://github.com/o/r/pull/7","baseRefName":"develop","headRefOid":"abc","mergeStateStatus":"BLOCKED","autoMergeRequest":null,"title":"extra"},
{"number":8,"url":"https://github.com/o/r/pull/8","baseRefName":"main","headRefOid":"def","mergeStateStatus":"HAS_HOOKS","autoMergeRequest":{"enabledAt":"x","mergeMethod":"MERGE"}}]`

func TestGitHubOpenPullRequestsListsAnyBase(t *testing.T) {
	cli := newFakeCLI(t, ok("pr list", ghList))
	got, err := ghForge(cli).OpenPullRequests(t.TempDir(), "epic/x")
	want := []PullRequest{
		{Number: 7, Base: "develop", Head: "abc", Mergeable: "blocked", URL: "https://github.com/o/r/pull/7"},
		{Number: 8, Base: "main", Head: "def", Mergeable: "has_hooks", AutoMerge: true, URL: "https://github.com/o/r/pull/8"},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v %v", got, err)
	}
	if got := cli.Args()[0]; got != "pr list --head epic/x --state open --json number,url,baseRefName,headRefOid,mergeStateStatus,autoMergeRequest" {
		t.Fatalf("%q", got)
	}
}

func TestGitHubCreatePullRequestOpensToDevelopWithoutPush(t *testing.T) {
	cli := newFakeCLI(t, ok("pr create", "Creating pull request for epic/x into develop\nhttps://github.com/o/r/pull/12\n"))
	got, err := ghForge(cli).CreatePullRequest(t.TempDir(), "epic/x", "Epic", "Epic: a\nHead: b")
	if err != nil || got.Number != 12 || got.URL != "https://github.com/o/r/pull/12" || got.Base != "develop" {
		t.Fatalf("%+v %v", got, err)
	}
	want := "pr create --base develop --head epic/x --title Epic --body Epic: a\\nHead: b"
	if args := cli.Args(); len(args) != 1 || args[0] != want {
		t.Fatalf("%q", args)
	}
}

func TestGitHubWritesCarryTheDesignedCommands(t *testing.T) {
	cli := newFakeCLI(t, ok("pr merge", ""))
	g := ghForge(cli)
	if err := g.EnableAutoMerge(t.TempDir(), 5, "abc"); err != nil {
		t.Fatal(err)
	}
	if err := g.DisableAutoMerge(t.TempDir(), 5); err != nil {
		t.Fatal(err)
	}
	want := []string{"pr merge 5 --auto --merge --match-head-commit abc", "pr merge 5 --disable-auto"}
	if got := cli.Args(); !reflect.DeepEqual(got, want) {
		t.Fatalf("%q", got)
	}
}

func TestGitHubNeverPushesNorMergesPlainly(t *testing.T) {
	cli := newFakeCLI(t, ok("pr list", "[]"), ok("pr create", "https://github.com/o/r/pull/1\n"), ok("pr merge", ""))
	g := ghForge(cli)
	dir := t.TempDir()
	_, _ = g.OpenPullRequests(dir, "b")
	_, _ = g.CreatePullRequest(dir, "b", "t", "x")
	_ = g.EnableAutoMerge(dir, 1, "h")
	_ = g.DisableAutoMerge(dir, 1)
	for _, c := range cli.Args() {
		if strings.Contains(c, "push") || (strings.Contains(c, "pr merge") && !strings.Contains(c, "--auto") && !strings.Contains(c, "--disable-auto")) {
			t.Errorf("forbidden command: %q", c)
		}
	}
	for _, c := range cli.Calls() {
		if c[2] != "1" {
			t.Errorf("prompts not disabled: %v", c)
		}
	}
}

func TestGitHubErrors(t *testing.T) {
	g := func(rule scriptRule) GitHubForge { return ghForge(newFakeCLI(t, rule)) }
	if _, err := g(failing("pr list", "first\nHTTP 502 bad gateway")).OpenPullRequests(t.TempDir(), "b"); err == nil || err.Error() != "HTTP 502 bad gateway" {
		t.Errorf("stderr line: %v", err)
	}
	if _, err := g(ok("pr list", "garbage")).OpenPullRequests(t.TempDir(), "b"); err == nil || err.Error() != "unexpected gh output" {
		t.Errorf("garbage: %v", err)
	}
	if _, err := g(ok("pr create", "no url here")).CreatePullRequest(t.TempDir(), "b", "t", "x"); err == nil || err.Error() != "unexpected gh output" {
		t.Errorf("no url: %v", err)
	}
	t.Setenv("PATH", t.TempDir())
	if _, err := (GitHubForge{}).OpenPullRequests(t.TempDir(), "b"); err == nil || err.Error() != "gh not found" {
		t.Errorf("not found: %v", err)
	}
	if err := (GitHubForge{}).EnableAutoMerge(t.TempDir(), 1, "h"); err == nil || err.Error() != "gh not found" {
		t.Errorf("not found: %v", err)
	}
}

func TestGitHubWriteErrorKeepsTheWholeStderr(t *testing.T) {
	g := ghForge(newFakeCLI(t, failing("pr merge", "Pull request is in clean status")))
	err := g.EnableAutoMerge(t.TempDir(), 1, "h")
	var cerr *cliError
	if err == nil || !errors.As(err, &cerr) || !strings.Contains(cerr.Stderr, "clean status") {
		t.Fatalf("%v", err)
	}
}
