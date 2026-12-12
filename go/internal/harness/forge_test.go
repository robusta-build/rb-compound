package harness

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Scenario of reference: branch epic/x of a repository whose epic file `features/x/x.epic.md` is titled `# Epic`,
// delivery.branch is epic/x, and a fake Forge answers instead of gh or glab. Each test breaks one condition.

type fakeForge struct {
	settings []ForgeSetting
	open     [][]PullRequest // one reading per OpenPullRequests call, the last one repeats
	created  PullRequest
	calls    []string
	listErr  error
	writeErr error
	title    string
	body     string
	enabled  string
}

func (f *fakeForge) Settings(dir string) []ForgeSetting { return f.settings }

func (f *fakeForge) OpenPullRequests(dir, branch string) ([]PullRequest, error) {
	f.calls = append(f.calls, "list "+branch)
	if f.listErr != nil {
		return nil, f.listErr
	}
	if len(f.open) == 0 {
		return nil, nil
	}
	i := 0
	for _, c := range f.calls {
		if strings.HasPrefix(c, "list ") {
			i++
		}
	}
	return f.open[min(i-1, len(f.open)-1)], nil
}

func (f *fakeForge) CreatePullRequest(dir, branch, title, body string) (PullRequest, error) {
	f.calls = append(f.calls, "create "+branch)
	f.title, f.body = title, body
	return f.created, f.writeErr
}

func (f *fakeForge) EnableAutoMerge(dir string, number int, head string) error {
	f.calls = append(f.calls, "enable "+itoa(number)+" "+head)
	return f.writeErr
}

func (f *fakeForge) DisableAutoMerge(dir string, number int) error {
	f.calls = append(f.calls, "disable "+itoa(number))
	return f.writeErr
}

func (f *fakeForge) wrote() bool {
	for _, c := range f.calls {
		if !strings.HasPrefix(c, "list ") {
			return true
		}
	}
	return false
}

type forgeScene struct {
	scene
	head string
	f    *fakeForge
}

func newForgeScene(t *testing.T) forgeScene {
	t.Helper()
	s := newScene(t, "")
	st, err := Open(s.dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := seededLaunch(t, st, LaunchRequest{Preset: ATW, Target: "B1"}); err != nil {
		t.Fatal(err)
	}
	if err := st.Deliver("epic/x"); err != nil {
		t.Fatal(err)
	}
	return forgeScene{s, headOf(t, s.dir), &fakeForge{}}
}

func (s forgeScene) in() ForgeInput { return ForgeInput{Dir: s.dir, Forge: s.f, Epic: s.epic} }

func (s forgeScene) pr(n int, base string, mutate func(*PullRequest)) PullRequest {
	pr := PullRequest{Number: n, Base: base, Head: s.head, Mergeable: "blocked", URL: "https://forge/pull/" + itoa(n)}
	if mutate != nil {
		mutate(&pr)
	}
	return pr
}

func wantFailure(t *testing.T, err error, want string) {
	t.Helper()
	var failure *ForgeFailure
	if !errors.As(err, &failure) || failure.Error() != want {
		t.Fatalf("got %v, want %q", err, want)
	}
}

func TestDetectForgeReadsTheHostOfOrigin(t *testing.T) {
	for _, tc := range []struct {
		url  string
		want ForgeKind
	}{
		{"https://github.com/o/r.git", ForgeGitHub},
		{"git@github.com:o/r.git", ForgeGitHub},
		{"ssh://git@GitHub.com:22/o/r.git", ForgeGitHub},
		{"https://gitlab.com/o/r.git", ForgeGitLab},
		{"git@gitlab.example.org:o/r.git", ForgeGitLab},
		{"ssh://git@my-gitlab.corp:2222/o/r", ForgeGitLab},
	} {
		dir := newRepo(t)
		git(t, dir, "remote", "add", "origin", tc.url)
		if got, err := DetectForge(dir); err != nil || got != tc.want {
			t.Errorf("%s: %q %v", tc.url, got, err)
		}
	}
}

func TestDetectForgeErrors(t *testing.T) {
	if _, err := DetectForge(t.TempDir()); !errors.Is(err, ErrNotRepository) {
		t.Errorf("not a repository: %v", err)
	}
	dir := newRepo(t)
	if _, err := DetectForge(dir); !errors.Is(err, ErrNoOrigin) {
		t.Errorf("no origin: %v", err)
	}
	git(t, dir, "remote", "add", "origin", "https://git.example.com/o/r.git")
	_, err := DetectForge(dir)
	if !errors.Is(err, ErrUnknownForge) || err.Error() != "unknown forge host git.example.com" {
		t.Errorf("unknown host: %v", err)
	}
}

func TestCheckForgeListsTheSettingsOfTheForgeWithoutTheStateFile(t *testing.T) {
	dir := newRepo(t)
	f := &fakeForge{settings: []ForgeSetting{{"auto-merge", "missing", ""}, {"admins", "unreadable", "HTTP 403"}}}
	got, err := CheckForge(ForgeInput{Dir: dir, Forge: f})
	if err != nil || len(got) != 2 || got[0].Line() != "auto-merge: missing" || got[1].Line() != "admins: unreadable HTTP 403" {
		t.Fatalf("%v %v", got, err)
	}
	if f.wrote() || len(f.calls) != 0 {
		t.Fatalf("calls %v", f.calls)
	}
}

func TestCheckForgeKindWinsOverTheHostOfOrigin(t *testing.T) {
	dir := newRepo(t)
	git(t, dir, "remote", "add", "origin", "https://git.example.com/o/r.git")
	cli := newFakeCLI(t, failing("api", "boom"))
	_, err := CheckForge(ForgeInput{Dir: dir})
	if !errors.Is(err, ErrUnknownForge) {
		t.Fatalf("without kind: %v", err)
	}
	settings, err := CheckForge(ForgeInput{Dir: dir, Kind: ForgeGitHub, Forge: GitHubForge{Gh: cli.Path, Env: cli.Env}})
	if err != nil || len(settings) != 4 {
		t.Fatalf("with kind: %v %v", settings, err)
	}
	if _, err := CheckForge(ForgeInput{Dir: t.TempDir(), Kind: ForgeGitHub}); !errors.Is(err, ErrNotRepository) {
		t.Fatalf("outside a repository: %v", err)
	}
}

func TestForgeCommandsRefuseBeforeAnyForgeCall(t *testing.T) {
	commands := map[string]func(ForgeInput) error{
		"open-pr":    func(in ForgeInput) error { _, err := OpenPullRequest(in); return err },
		"auto-merge": func(in ForgeInput) error { _, err := RequestAutoMerge(in); return err },
		"cancel":     func(in ForgeInput) error { _, err := CancelAutoMerge(in); return err },
	}
	for name, run := range commands {
		t.Run(name, func(t *testing.T) {
			s := newForgeScene(t)
			git(t, s.dir, "checkout", "-q", "main")
			wantFailure(t, run(s.in()), "refused: protected branch main")
			git(t, s.dir, "checkout", "-q", "--detach")
			wantFailure(t, run(s.in()), "refused: protected branch detached HEAD")
			git(t, s.dir, "checkout", "-q", "-b", "master")
			wantFailure(t, run(s.in()), "refused: protected branch master")
			git(t, s.dir, "checkout", "-q", "-b", "develop")
			wantFailure(t, run(s.in()), "refused: protected branch develop")
			git(t, s.dir, "checkout", "-q", "-b", "other")
			wantFailure(t, run(s.in()), "refused: not the delivery branch other, delivery epic/x")
			if len(s.f.calls) != 0 {
				t.Fatalf("forge called: %v", s.f.calls)
			}
		})
	}
}

func TestForgeCommandsRefuseWithoutExplicitDelivery(t *testing.T) {
	s := newScene(t, "")
	st, _ := Open(s.dir)
	if _, err := seededLaunch(t, st, LaunchRequest{Preset: ATW, Target: "B1"}); err != nil {
		t.Fatal(err)
	}
	f := &fakeForge{}
	_, err := RequestAutoMerge(ForgeInput{Dir: s.dir, Forge: f})
	wantFailure(t, err, "refused: no explicit delivery")
	if len(f.calls) != 0 {
		t.Fatalf("forge called: %v", f.calls)
	}
}

func TestForgeCommandsNeedTheStateFileAndARepository(t *testing.T) {
	s := newScene(t, "")
	if _, err := RequestAutoMerge(ForgeInput{Dir: s.dir, Forge: &fakeForge{}}); !errors.Is(err, ErrAbsent) {
		t.Errorf("no state file: %v", err)
	}
	if _, err := OpenPullRequest(ForgeInput{Dir: t.TempDir(), Forge: &fakeForge{}}); !errors.Is(err, ErrNotRepository) {
		t.Errorf("not a repository: %v", err)
	}
}

func TestForgeCommandsDetectTheForgeWhenNoneIsGiven(t *testing.T) {
	s := newForgeScene(t)
	if _, err := RequestAutoMerge(ForgeInput{Dir: s.dir}); !errors.Is(err, ErrNoOrigin) {
		t.Fatalf("no origin: %v", err)
	}
	git(t, s.dir, "remote", "add", "origin", "https://git.example.com/o/r.git")
	if _, err := RequestAutoMerge(ForgeInput{Dir: s.dir}); !errors.Is(err, ErrUnknownForge) {
		t.Fatalf("unknown host: %v", err)
	}
}

func TestOpenPullRequestOpensWithTheEpicTitleAndAFixedBody(t *testing.T) {
	s := newForgeScene(t)
	s.f.created = s.pr(12, "develop", nil)
	got, err := OpenPullRequest(s.in())
	if err != nil || got.Outcome != Opened || got.Line() != "opened #12 https://forge/pull/12" {
		t.Fatalf("%+v %v", got, err)
	}
	if s.f.title != "Epic" {
		t.Errorf("title %q", s.f.title)
	}
	if want := "Epic: features/x/x.epic.md\nHead: " + s.head; s.f.body != want {
		t.Errorf("body %q, want %q", s.f.body, want)
	}
	if strings.Contains(strings.ToLower(s.f.body), "claude") || strings.Count(s.f.body, "\n") != 1 {
		t.Errorf("body carries more than two lines: %q", s.f.body)
	}
}

func TestOpenPullRequestTakesTheEpicOfTheFlag(t *testing.T) {
	s := newForgeScene(t)
	mkdirPut(t, s.dir, "features/y/y.epic.md", "---\nepic: y\n# a comment of the frontmatter\n---\n# Other epic\n")
	s.f.created = s.pr(3, "develop", nil)
	in := s.in()
	in.Epic = "features/y/y.epic.md"
	if _, err := OpenPullRequest(in); err != nil || s.f.title != "Other epic" || !strings.HasPrefix(s.f.body, "Epic: features/y/y.epic.md\n") {
		t.Fatalf("%v %q %q", err, s.f.title, s.f.body)
	}
}

func TestOpenPullRequestReusesAnOpenOneToDevelop(t *testing.T) {
	s := newForgeScene(t)
	s.f.open = [][]PullRequest{{s.pr(7, "develop", nil)}}
	got, err := OpenPullRequest(s.in())
	if err != nil || got.Line() != "reused #7 https://forge/pull/7" {
		t.Fatalf("%+v %v", got, err)
	}
	if s.f.wrote() {
		t.Fatalf("calls %v", s.f.calls)
	}
}

func TestOpenPullRequestRefusesAnOpenOneToAnotherBase(t *testing.T) {
	s := newForgeScene(t)
	s.f.open = [][]PullRequest{{s.pr(9, "main", nil)}}
	_, err := OpenPullRequest(s.in())
	wantFailure(t, err, "refused: other base main #9")
	if s.f.wrote() {
		t.Fatalf("calls %v", s.f.calls)
	}
}

func TestOpenPullRequestPrefersTheOneToDevelopOverAnotherBase(t *testing.T) {
	s := newForgeScene(t)
	s.f.open = [][]PullRequest{{s.pr(9, "main", nil), s.pr(10, "develop", nil)}}
	if got, err := OpenPullRequest(s.in()); err != nil || got.Outcome != Reused || got.PR.Number != 10 {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestOpenPullRequestOpensAgainWhenOnlyAClosedOneExists(t *testing.T) {
	s := newForgeScene(t)
	s.f.open = [][]PullRequest{{}}
	s.f.created = s.pr(21, "develop", nil)
	got, err := OpenPullRequest(s.in())
	if err != nil || got.Line() != "opened #21 https://forge/pull/21" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestOpenPullRequestEpicErrors(t *testing.T) {
	s := newForgeScene(t)
	in := s.in()
	in.Epic = "features/x/none.epic.md"
	if _, err := OpenPullRequest(in); !errors.Is(err, ErrNotEpic) {
		t.Errorf("not an epic: %v", err)
	}
	mkdirPut(t, s.dir, "features/z/z.epic.md", "---\nepic: z\n---\nno title\n")
	in.Epic = "features/z/z.epic.md"
	if _, err := OpenPullRequest(in); !errors.Is(err, ErrNotEpic) {
		t.Errorf("no title: %v", err)
	}
	git(t, s.dir, "checkout", "-q", "-b", "feat/free")
	st, _ := Open(s.dir)
	if err := st.Deliver("feat/free"); err != nil {
		t.Fatal(err)
	}
	noEpic := s.in()
	noEpic.Epic = ""
	if _, err := OpenPullRequest(noEpic); !errors.Is(err, ErrNoEpic) {
		t.Errorf("no epic for the branch: %v", err)
	}
	if s.f.wrote() {
		t.Errorf("calls %v", s.f.calls)
	}
}

func TestOpenPullRequestForgeErrors(t *testing.T) {
	s := newForgeScene(t)
	s.f.listErr = errors.New("gh not found")
	_, err := OpenPullRequest(s.in())
	wantFailure(t, err, "refused: forge error gh not found")
	s.f.listErr, s.f.writeErr = nil, errors.New("HTTP 422 already exists")
	_, err = OpenPullRequest(s.in())
	wantFailure(t, err, "refused: forge error HTTP 422 already exists")
}

func TestRequestAutoMergeArmsTheHeadAndReportsTheStateRead(t *testing.T) {
	s := newForgeScene(t)
	s.f.open = [][]PullRequest{
		{s.pr(5, "develop", nil)},
		{s.pr(5, "develop", func(p *PullRequest) { p.AutoMerge, p.Mergeable = true, "blocked" })},
	}
	got, err := RequestAutoMerge(s.in())
	if err != nil || got.Outcome != Requested || got.Line() != "requested #5 blocked" {
		t.Fatalf("%+v %v", got, err)
	}
	want := []string{"list epic/x", "enable 5 " + s.head, "list epic/x"}
	if strings.Join(s.f.calls, "|") != strings.Join(want, "|") {
		t.Fatalf("calls %v", s.f.calls)
	}
}

func TestRequestAutoMergeNamesTheConflictOfADirtyPullRequest(t *testing.T) {
	s := newForgeScene(t)
	dirty := s.pr(5, "develop", func(p *PullRequest) { p.Mergeable = "dirty" })
	s.f.open = [][]PullRequest{{dirty}}
	got, err := RequestAutoMerge(s.in())
	if err != nil || got.Line() != "requested #5 dirty" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestRequestAutoMergeReportsMergedWhenThePullRequestIsGone(t *testing.T) {
	s := newForgeScene(t)
	s.f.open = [][]PullRequest{{s.pr(8, "develop", nil)}, {}}
	got, err := RequestAutoMerge(s.in())
	if err != nil || got.Line() != "requested #8 merged" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestRequestAutoMergeRefusesWithoutAnOpenPullRequestToDevelop(t *testing.T) {
	s := newForgeScene(t)
	s.f.open = [][]PullRequest{{s.pr(2, "main", nil)}}
	_, err := RequestAutoMerge(s.in())
	wantFailure(t, err, "refused: no open pull request")
	if s.f.wrote() {
		t.Fatalf("calls %v", s.f.calls)
	}
}

func TestRequestAutoMergeRefusesAForgeHeadOtherThanHead(t *testing.T) {
	s := newForgeScene(t)
	s.f.open = [][]PullRequest{{s.pr(2, "develop", func(p *PullRequest) { p.Head = "abc123" })}}
	_, err := RequestAutoMerge(s.in())
	wantFailure(t, err, "refused: head differs abc123, head "+s.head)
	if s.f.wrote() {
		t.Fatalf("calls %v", s.f.calls)
	}
}

func TestRequestAutoMergeRefusesAMergeableNowPullRequestWithoutAMergeCall(t *testing.T) {
	for _, state := range []string{"clean", "has_hooks", "unstable"} {
		s := newForgeScene(t)
		s.f.open = [][]PullRequest{{s.pr(6, "develop", func(p *PullRequest) { p.Mergeable = state })}}
		_, err := RequestAutoMerge(s.in())
		wantFailure(t, err, "refused: mergeable now #6")
		if s.f.wrote() {
			t.Fatalf("%s: calls %v", state, s.f.calls)
		}
	}
}

func TestRequestAutoMergeTakesAnUnknownStateAsNotMergeableNow(t *testing.T) {
	s := newForgeScene(t)
	s.f.open = [][]PullRequest{{s.pr(6, "develop", func(p *PullRequest) { p.Mergeable = "unknown" })}}
	got, err := RequestAutoMerge(s.in())
	if err != nil || got.Line() != "requested #6 unknown" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestRequestAutoMergeSendsNothingWhenAlreadyArmed(t *testing.T) {
	s := newForgeScene(t)
	s.f.open = [][]PullRequest{{s.pr(4, "develop", func(p *PullRequest) { p.AutoMerge = true })}}
	got, err := RequestAutoMerge(s.in())
	if err != nil || got.Line() != "armed #4 blocked" {
		t.Fatalf("%+v %v", got, err)
	}
	if s.f.wrote() {
		t.Fatalf("calls %v", s.f.calls)
	}
}

func TestRequestAutoMergeReadsAGhRefusalOfAMergeablePullRequest(t *testing.T) {
	for _, line := range []string{"Pull request is in clean status", "Pull request is in unstable status"} {
		s := newForgeScene(t)
		s.f.open = [][]PullRequest{{s.pr(3, "develop", func(p *PullRequest) { p.Mergeable = "unknown" })}}
		s.f.writeErr = &cliError{Line: line, Stderr: "x\n" + line + "\n"}
		_, err := RequestAutoMerge(s.in())
		wantFailure(t, err, "refused: mergeable now #3")
	}
}

func TestRequestAutoMergeForgeErrors(t *testing.T) {
	s := newForgeScene(t)
	s.f.open = [][]PullRequest{{s.pr(3, "develop", nil)}}
	s.f.writeErr = errors.New("HTTP 500 boom")
	_, err := RequestAutoMerge(s.in())
	wantFailure(t, err, "refused: forge error HTTP 500 boom")
	s.f.writeErr, s.f.listErr = nil, errors.New("glab not found")
	_, err = RequestAutoMerge(s.in())
	wantFailure(t, err, "refused: forge error glab not found")
}

func TestRequestAutoMergeNeverPushesOrMerges(t *testing.T) {
	s := newForgeScene(t)
	s.f.open = [][]PullRequest{{s.pr(3, "develop", nil)}}
	before := git(t, s.dir, "rev-parse", "HEAD") + git(t, s.dir, "branch", "-a")
	if _, err := RequestAutoMerge(s.in()); err != nil {
		t.Fatal(err)
	}
	if after := git(t, s.dir, "rev-parse", "HEAD") + git(t, s.dir, "branch", "-a"); after != before {
		t.Fatal("repository changed")
	}
}

func TestCancelAutoMergeDisarms(t *testing.T) {
	s := newForgeScene(t)
	s.f.open = [][]PullRequest{
		{s.pr(5, "develop", func(p *PullRequest) { p.AutoMerge = true })},
		{s.pr(5, "develop", func(p *PullRequest) { p.Mergeable = "behind" })},
	}
	got, err := CancelAutoMerge(s.in())
	if err != nil || got.Line() != "cancelled #5 behind" {
		t.Fatalf("%+v %v", got, err)
	}
	if want := "list epic/x|disable 5|list epic/x"; strings.Join(s.f.calls, "|") != want {
		t.Fatalf("calls %v", s.f.calls)
	}
}

func TestCancelAutoMergeWithNothingArmedSendsNothing(t *testing.T) {
	s := newForgeScene(t)
	s.f.open = [][]PullRequest{{s.pr(5, "develop", nil)}}
	got, err := CancelAutoMerge(s.in())
	if err != nil || got.Line() != "not armed #5 blocked" {
		t.Fatalf("%+v %v", got, err)
	}
	if s.f.wrote() {
		t.Fatalf("calls %v", s.f.calls)
	}
}

func TestCancelAutoMergeDoesNotCheckTheHead(t *testing.T) {
	s := newForgeScene(t)
	armed := s.pr(5, "develop", func(p *PullRequest) { p.AutoMerge, p.Head = true, "old" })
	s.f.open = [][]PullRequest{{armed}}
	if got, err := CancelAutoMerge(s.in()); err != nil || got.Outcome != Cancelled {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestCancelAutoMergeRefusesWithoutAnOpenPullRequest(t *testing.T) {
	s := newForgeScene(t)
	_, err := CancelAutoMerge(s.in())
	wantFailure(t, err, "refused: no open pull request")
	s.f.listErr = errors.New("gh not found")
	_, err = CancelAutoMerge(s.in())
	wantFailure(t, err, "refused: forge error gh not found")
}

func TestForgeSettingLines(t *testing.T) {
	for _, tc := range []struct {
		s    ForgeSetting
		want string
	}{
		{ForgeSetting{"auto-merge", "missing", ""}, "auto-merge: missing"},
		{ForgeSetting{"version", "missing", "17.6.2, need 17.7"}, "version: missing 17.6.2, need 17.7"},
		{ForgeSetting{"admins", "unreadable", "gh not found"}, "admins: unreadable gh not found"},
	} {
		if got := tc.s.Line(); got != tc.want {
			t.Errorf("%q, want %q", got, tc.want)
		}
	}
}

func TestForgeFailureLines(t *testing.T) {
	for _, tc := range []struct {
		f    ForgeFailure
		want string
	}{
		{ForgeFailure{ForgeNoDelivery, ""}, "refused: no explicit delivery"},
		{ForgeFailure{ForgeProtectedBranch, "develop"}, "refused: protected branch develop"},
		{ForgeFailure{ForgeNotDeliveryBranch, "a, delivery b"}, "refused: not the delivery branch a, delivery b"},
		{ForgeFailure{ForgeOtherBase, "main #4"}, "refused: other base main #4"},
		{ForgeFailure{ForgeNoOpenPullRequest, ""}, "refused: no open pull request"},
		{ForgeFailure{ForgeHeadDiffers, "a, head b"}, "refused: head differs a, head b"},
		{ForgeFailure{ForgeMergeableNow, "#4"}, "refused: mergeable now #4"},
		{ForgeFailure{ForgeError, "x"}, "refused: forge error x"},
	} {
		if got := tc.f.Error(); got != tc.want {
			t.Errorf("%q, want %q", got, tc.want)
		}
	}
}

func TestForgeCommandsOnlyReadTheStateFileOfTheWorktree(t *testing.T) {
	s := newForgeScene(t)
	before, _ := os.ReadFile(filepath.Join(s.dir, ".harness-state.json"))
	s.f.open = [][]PullRequest{{s.pr(5, "develop", nil)}}
	if _, err := RequestAutoMerge(s.in()); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(filepath.Join(s.dir, ".harness-state.json"))
	if string(before) != string(after) {
		t.Fatal("state file changed")
	}
}
