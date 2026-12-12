package hook

import (
	"bytes"
	"encoding/json"
	"errors"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/cli"
	"github.com/robusta-build/rb-compound/go/internal/harness"
)

// testBranch is the current branch of the directories of the table; the feature branch unless a directory says develop.
func testBranch(dir string) (string, error) {
	switch {
	case dir == "/detached":
		return "", errors.New("detached HEAD")
	case dir == "/dev" || strings.HasSuffix(dir, "other"):
		return "develop", nil
	case dir == "/repo" || dir == "C:/work/repo" || dir == `C:\work\repo` || strings.HasSuffix(dir, "feat"):
		return "feature/x", nil
	}
	return "", errors.New("unknown directory " + dir)
}

type pushCase struct {
	command string
	refused string // substring of the reason, empty to pass
}

func runTable(t *testing.T, tool string, cwd string, cases []pushCase) {
	t.Helper()
	for _, c := range cases {
		reason := pushVerdict(tool, c.command, cwd, testBranch)
		switch {
		case c.refused == "" && reason != "":
			t.Errorf("%s: %q refused: %s", tool, c.command, reason)
		case c.refused != "" && !strings.Contains(reason, c.refused):
			t.Errorf("%s: %q want refusal with %q, got %q", tool, c.command, c.refused, reason)
		}
	}
}

func TestPushGuardProtectedBranchesAndFeatureBranch(t *testing.T) {
	runTable(t, "Bash", "/repo", []pushCase{
		{"git push origin develop", "protected branch develop refused: an ATW run is active"},
		{"git push origin main", "protected branch main"},
		{"git push origin master", "protected branch master"},
		{"git push origin feature/x", ""},
		{"git push --force-with-lease origin feature/x", ""},
		{"git push --force-with-lease=feature/x:abc origin feature/x", ""},
		{"git push -u origin develop", "branch develop"},
		{"git push origin HEAD:develop", "branch develop"},
		{"git push origin +develop", "branch develop"},
		{"git push origin feature:refs/heads/develop", "branch develop"},
		{"git push origin :develop", "branch develop"},
		{"git push origin refs/heads/main", "branch main"},
		{"git push origin HEAD:refs/heads/main", "branch main"},
		{"git push origin develop-2", ""},
		{"git push origin feature/develop", ""},
		{"git push origin develop:feature/x", ""},
		{"git push origin ^develop feature/x", ""},
		{"git push origin refs/tags/v1", ""},
		{"git push -o develop origin feature/x", ""},
		{"git push -o ci.skip origin feature/x", ""},
		{"git push origin feature/x develop", "branch develop"},
	})
}

func TestPushGuardWholeRepositoryPushes(t *testing.T) {
	runTable(t, "Bash", "/repo", []pushCase{
		{"git push --all origin", "--all pushes every local branch"},
		{"git push --mirror", "--mirror pushes every local branch"},
		{"git push --branches origin", "--branches pushes every local branch"},
		{"git push --tags", ""},
		{"git push --tags origin", ""},
		{"git push origin tag v1", ""},
		{"git push origin --tags", ""},
	})
}

func TestPushGuardDelete(t *testing.T) {
	runTable(t, "Bash", "/repo", []pushCase{
		{"git push origin --delete develop", "branch develop"},
		{"git push origin -d main", "branch main"},
		{"git push origin --delete feature/x", ""},
		{"git push -d origin feature/x", ""},
	})
}

func TestPushGuardCurrentBranchTargets(t *testing.T) {
	runTable(t, "Bash", "/repo", []pushCase{
		{"git push", ""},
		{"git push origin", ""},
		{"git push origin HEAD", ""},
		{"git push origin @", ""},
		{"git -C /dev push", "protected branch develop"},
		{"git -C /dev push origin HEAD", "protected branch develop"},
		{"git -C /dev push origin feature/x", ""},
		{"git -C /detached push", "current branch of /detached cannot be read"},
		{"git -C /nowhere push origin", "cannot be read"},
		{"git -C /detached push origin feature/x", ""},
		{"git --git-dir=/x/.git push", "cannot be read"},
		{"git --git-dir /x/.git push origin HEAD", "cannot be read"},
		{"git --work-tree=/x push", "cannot be read"},
		{"git --git-dir=/x push origin feature/x", ""},
		{"git -c remote.origin.push=HEAD:develop push", "cannot be read"},
		{"git -c push.default=matching push", "cannot be read"},
		{"git -c user.name=x push origin feature/x", ""},
		{"git -c user.name=x push", ""},
	})
}

func TestPushGuardNonLiteralTargets(t *testing.T) {
	runTable(t, "Bash", "/repo", []pushCase{
		{"git push origin $BRANCH", "the target $BRANCH is not a literal branch name"},
		{`git push origin "$BRANCH"`, "not a literal branch name"},
		{"git push origin $(git branch --show-current)", "not a literal branch name"},
		{"git push origin `git branch --show-current`", "not a literal branch name"},
		{"git push origin 'refs/heads/*:refs/heads/*'", "not a literal branch name"},
		{"git push origin feature/*", "not a literal branch name"},
		{"git push origin feat?", "not a literal branch name"},
		{"git push origin ~/x", "not a literal branch name"},
		{`git push origin '$BRANCH'`, ""},
		{`git push origin \$BRANCH`, ""},
	})
}

func TestPushGuardChainsAndDirectories(t *testing.T) {
	runTable(t, "Bash", "/repo", []pushCase{
		{"git status && git push origin develop", "branch develop"},
		{"git status; git push origin develop", "branch develop"},
		{"git status || git push origin develop", "branch develop"},
		{"git status\ngit push origin develop", "branch develop"},
		{"git push origin develop | tee out", "branch develop"},
		{"git push origin develop &", "branch develop"},
		{"(git push origin develop)", "branch develop"},
		{"git push origin develop 2>&1", "branch develop"},
		{"git push origin develop >/dev/null 2>&1", "branch develop"},
		{"git push origin feature/x 2>&1 | tail -1", ""},
		{"git push origin feature/x > out.txt", ""},
		{"cd ../other && git push", "protected branch develop"},
		{"cd ../other && git push origin feature/x", ""},
		{"cd ../other; cd ../feat && git push", ""},
		{"cd /dev && git push", "protected branch develop"},
		{"pushd /dev; git push", "protected branch develop"},
		{"cd - && git push", "cannot be read"},
		{"cd ~ && git push", "cannot be read"},
		{"cd $WORK && git push", "cannot be read"},
		{"cd && git push", "cannot be read"},
		{"cd /dev && git -C ../feat push", ""},
		{"cd /repo && cd /dev && git push", "protected branch develop"},
		{"GIT_TRACE=1 git push origin develop", "branch develop"},
		{"/usr/bin/git push origin develop", "branch develop"},
		{"env git push origin develop", "branch develop"},
		{"echo $(git push origin develop)", "branch develop"},
		{"echo `git push origin develop`", "branch develop"},
		{"cat <(git push origin develop)", "branch develop"},
		{"xargs git push origin develop", "branch develop"},
	})
}

func TestPushGuardWrappers(t *testing.T) {
	runTable(t, "Bash", "/repo", []pushCase{
		{`bash -c "git push origin develop"`, "branch develop"},
		{`sh -c 'git push origin main'`, "branch main"},
		{`zsh -lc "git push origin master"`, "branch master"},
		{`/bin/dash -c "git push origin develop"`, "branch develop"},
		{`bash -l -c "git push origin develop"`, "branch develop"},
		{`bash -c "bash -c 'git push origin develop'"`, "branch develop"},
		{`bash -c "git push"`, ""},
		{`bash -c "cd /dev && git push"`, "protected branch develop"},
		{`bash -c "git push origin $BR"`, "not a literal branch name"},
		{`bash push.sh`, ""},
		{`bash -c "git push origin feature/x"`, ""},
		{`eval git push origin develop`, "branch develop"},
		{`eval "git push origin main"`, "branch main"},
		{`pwsh -Command "git push origin develop"`, "branch develop"},
		{`powershell -c "git push origin develop"`, "branch develop"},
		{`pwsh -NoProfile -Command git push origin main`, "branch main"},
		{`pwsh -File push.ps1`, ""},
		{`eval eval eval eval git push origin develop`, "branch develop"},
		{`eval eval eval eval eval git push origin develop`, "cannot be read"},
	})
}

func TestPushGuardDataIsNotACommand(t *testing.T) {
	heredoc := "git commit -m \"$(cat <<'EOF'\nfix: don't git push origin develop\nEOF\n)\""
	runTable(t, "Bash", "/repo", []pushCase{
		{heredoc, ""},
		{"cat <<EOF\ngit push origin develop\nEOF\ngit push origin develop", "branch develop"},
		{"cat <<-EOF\n\tgit push origin develop\n\tEOF\n", ""},
		{"cat <<< 'git push origin develop'", ""},
		{"echo 'git push origin develop'", ""},
		{`echo "git push origin develop"`, ""},
		{"echo hi # git push origin develop", ""},
		{"# git push origin develop\ngit status", ""},
		{"git commit -m 'release: push develop'", ""},
		{"git commit -m \"release: push develop\"", ""},
		{"git log --oneline | grep push", ""},
		{"git pull origin develop --no-push", ""},
		{"rbc harness tidy push", ""},
		{"/x/go/bin/rbc harness tidy push", ""},
		{"git status", ""},
	})
}

func TestPushGuardUnreadableCommands(t *testing.T) {
	runTable(t, "Bash", "/repo", []pushCase{
		{"git push origin 'develop", "the command cannot be read"},
		{`GIT push origin "develop`, "cannot be read"},
		{"git push origin develop <<EOF\nnever closed", "cannot be read"},
		{"echo 'unclosed push", ""},
		{"echo \"unclosed git", ""},
		{"echo 'unclosed' ' push", ""},
	})
}

func TestPushGuardQuotingRulesOfPosix(t *testing.T) {
	runTable(t, "Bash", "/repo", []pushCase{
		{`git push origin 'develop'`, "branch develop"},
		{`git push origin "develop"`, "branch develop"},
		{`git push origin dev'elop'`, "branch develop"},
		{`git push origin dev\elop`, "branch develop"},
		{`git push origin "dev\"elop"`, ""},
		{`git push origin "dev\\"`, ""},
		{`git push "origin" 'ma'in`, "branch main"},
		{`git push origin ma\
in`, "branch main"},
		{`"git" push origin develop`, "branch develop"},
		{`git "push" origin develop`, "branch develop"},
		{`"C:\Program Files\Git\cmd\git.exe" push origin develop`, "branch develop"},
		{`GIT.EXE push origin develop`, "branch develop"},
	})
}

func TestPushGuardSameVerdictsWhateverThePathStyle(t *testing.T) {
	runTable(t, "Bash", "/repo", []pushCase{
		{`git -C "C:\work\repo" push origin develop`, "branch develop"},
		{`git -C C:/work/repo push origin develop`, "branch develop"},
		{`git -C C:/work/repo push origin feature/x`, ""},
		{`git -C "C:\work\repo" push origin feature/x`, ""},
		{`git -C C:/work/repo push`, ""},
		{`git -C "C:\work\repo" push`, ""},
		{`git -C /dev -C ../feat push`, ""},
	})
	runTable(t, "PowerShell", "/repo", []pushCase{
		{`git -C "C:\work\repo" push origin develop`, "branch develop"},
		{`git -C C:/work/repo push origin feature/x`, ""},
		{`git -C "C:\work\repo" push`, ""},
	})
}

func TestPushGuardPowerShell(t *testing.T) {
	runTable(t, "PowerShell", "/repo", []pushCase{
		{`& "C:\Program Files\Git\cmd\git.exe" push origin develop`, "branch develop"},
		{`Set-Location ..\other; git push`, "protected branch develop"},
		{`Set-Location -Path ..\other; git push`, "protected branch develop"},
		{`sl -LiteralPath ..\other ; git push`, "protected branch develop"},
		{`cd ..\other && git push origin feature/x`, ""},
		{`Push-Location ..\other; git push`, "protected branch develop"},
		{`Set-Location $env:WORK; git push`, "cannot be read"},
		{`pwsh -Command "git push origin develop"`, "branch develop"},
		{`powershell.exe -NoProfile -c "git push origin main"`, "branch main"},
		{`git push origin $branch`, "the target $branch is not a literal branch name"},
		{`git push origin $(Get-Branch)`, "not a literal branch name"},
		{`git push origin @branches`, "not a literal branch name"},
		{`git push origin feature/x`, ""},
		{`git push origin feature\x`, ""},
		{"git commit -m \"release `\"push develop`\"\"", ""},
		{`bash -c 'git push origin main'`, "branch main"},
		{`bash -c "git push origin feature/x"`, ""},
		{`Invoke-Expression "git push origin develop"`, "branch develop"},
		{`iex 'git push origin main'`, "branch main"},
		{`GIT.EXE push origin develop`, "branch develop"},
		{`Git Push origin develop`, ""},
		{`git push origin develop; echo x`, "branch develop"},
		{`if ($true) { git push origin develop }`, "branch develop"},
		{`git push origin develop 2>&1`, "branch develop"},
		{`git push origin feature/x 2>&1 | Out-Null`, ""},
		{`git push origin develop && git status`, "branch develop"},
		{"git commit -m @'\ngit push origin develop\n'@", ""},
		{"git commit -m @\"\ngit push origin develop\n\"@", ""},
		{`git commit -m 'it''s a push'`, ""},
		{`git commit -m "say ""push"" now"`, ""},
		{"<# git push origin develop #> echo hi", ""},
		{"# git push origin develop\ngit status", ""},
		{`git push origin 'dev''elop'`, ""},
		{`git push origin "develop`, "cannot be read"},
		{"git push origin develop <# never closed", "cannot be read"},
	})
}

func TestPushGuardPowerShellBackslashAndEscapes(t *testing.T) {
	runTable(t, "PowerShell", "/repo", []pushCase{
		{"git push origin dev`elop", "branch develop"},
		{"git push origin `$x", ""},
		{`git push origin "C:\dir\develop"`, ""},
	})
}

func TestReaderStaysFreeOfTheOperatingSystem(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "shell.go", nil, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	for _, imp := range file.Imports {
		switch imp.Path.Value {
		case `"path/filepath"`, `"os"`, `"runtime"`, `"os/exec"`:
			t.Errorf("shell.go imports %s", imp.Path.Value)
		}
	}
}

// gitRepo returns a repository on the given branch, with the state file of an ATW run when enforced.
func pushRepo(t *testing.T, branch string, enforce bool) string {
	t.Helper()
	dir, store := atwRepo(t)
	if out, err := exec.Command("git", "-C", dir, "symbolic-ref", "HEAD", "refs/heads/"+branch).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	if enforce {
		writeStory(t, dir, "s1", "ACTIVE", "")
		launchOn(t, store, "s1")
	}
	return dir
}

type runResult struct {
	code        int
	out, errOut string
}

func runPush(t *testing.T, dir string, e ev, change func(*Deps)) runResult {
	t.Helper()
	if _, ok := e["cwd"]; !ok {
		e["cwd"] = dir
	}
	raw, _ := json.Marshal(e)
	out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
	d := Deps{Env: envOf(map[string]string{"CLAUDE_PLUGIN_ROOT": testRoot}), Executable: noExecutable, Draw: fixedDraw(0.5),
		Open: harness.Open, Journal: harness.OpenJournal}
	if change != nil {
		change(&d)
	}
	code := Run(cli.Stdio{In: strings.NewReader(string(raw)), Out: out, Err: errOut}, d)
	return runResult{code, out.String(), errOut.String()}
}

func bash(command string) ev { return tool("Bash", ev{"command": command}) }

func journalOf(t *testing.T, dir string) []harness.RefusalLine {
	t.Helper()
	j, err := harness.OpenJournal(dir)
	if err != nil {
		t.Fatal(err)
	}
	lines, err := j.Read()
	if err != nil {
		t.Fatal(err)
	}
	return lines
}

func TestRunRefusesAPushOfDevelopInAnEnforcedRun(t *testing.T) {
	dir := pushRepo(t, "feature/x", true)
	r := runPush(t, dir, bash("git push origin develop"), nil)
	if r.code != 0 || r.errOut != "" {
		t.Fatalf("%+v", r)
	}
	if why := denied(t, r.out); !strings.Contains(why, "protected branch develop") {
		t.Errorf("reason: %s", why)
	}
	lines := journalOf(t, dir)
	if len(lines) != 1 || lines[0].Source != harness.SourceGuard || lines[0].Tool != "Bash" || lines[0].Command != "git push origin develop" ||
		!strings.Contains(lines[0].Reason, "develop") || lines[0].Date == "" {
		t.Errorf("journal: %+v", lines)
	}
}

func TestRunLetsTheFeatureBranchPassAndReadsTheRealCurrentBranch(t *testing.T) {
	dir := pushRepo(t, "feature/x", true)
	silent(t, runPush(t, dir, bash("git push --force-with-lease origin feature/x"), nil).code, "", "")
	if r := runPush(t, dir, bash("git push"), nil); r.out != "" || r.errOut != "" {
		t.Errorf("push of the feature branch refused: %+v", r)
	}
	onDevelop := pushRepo(t, "develop", true)
	r := runPush(t, onDevelop, bash("git push"), nil)
	if why := denied(t, r.out); !strings.Contains(why, "protected branch develop") {
		t.Errorf("reason: %s", why)
	}
	other := pushRepo(t, "feature/y", true)
	cmd := "cd " + onDevelop + " && git push"
	if why := denied(t, runPush(t, other, bash(cmd), nil).out); !strings.Contains(why, "develop") {
		t.Errorf("cd form: %s", why)
	}
	if r := runPush(t, other, bash("git -C "+onDevelop+" push origin feature/y"), nil); r.out != "" {
		t.Errorf("explicit feature target refused: %q", r.out)
	}
}

func TestRunBindsSubAgentsToo(t *testing.T) {
	dir := pushRepo(t, "feature/x", true)
	e := compound(bash("git push origin develop"))
	denied(t, runPush(t, dir, e, nil).out)
	denied(t, runPush(t, dir, boss(bash("git push origin main")), nil).out)
	denied(t, runPush(t, dir, ev{"hook_event_name": "PreToolUse", "tool_name": "Bash", "agent_id": "z", "agent_type": "other", "tool_input": ev{"command": "git push origin main"}}, nil).out)
}

func TestRunPowerShellToolIsReadWithItsOwnRulesAndJournaled(t *testing.T) {
	dir := pushRepo(t, "feature/x", true)
	r := runPush(t, dir, tool("PowerShell", ev{"command": `& "C:\Program Files\Git\cmd\git.exe" push origin develop`}), nil)
	denied(t, r.out)
	if lines := journalOf(t, dir); len(lines) != 1 || lines[0].Tool != "PowerShell" || lines[0].Source != harness.SourceGuard {
		t.Errorf("journal: %+v", lines)
	}
	if r := runPush(t, dir, tool("PowerShell", ev{"command": "git push origin $branch"}), nil); !strings.Contains(denied(t, r.out), "$branch") {
		t.Errorf("variable target: %q", r.out)
	}
}

func TestRunGuardAppliesNowhereElse(t *testing.T) {
	push := bash("git push origin develop")
	noState := pushRepo(t, "feature/x", false)
	silent(t, 0, runPush(t, noState, push, nil).out, runPush(t, noState, push, nil).errOut)
	if _, err := os.Stat(filepath.Join(noState, harness.DeniedFile)); err == nil {
		t.Error("journal written without a state file")
	}
	outside := t.TempDir()
	if r := runPush(t, outside, push, nil); r.code != 0 || r.out != "" {
		t.Errorf("outside a repository: %+v", r)
	}
	finished := pushRepo(t, "feature/x", true)
	store, _ := harness.Open(finished)
	_ = store.Finish()
	if r := runPush(t, finished, push, nil); r.out != "" || r.errOut != "" {
		t.Errorf("finished: %+v", r)
	}
	pmf, pmfStore := atwRepo(t)
	if out, err := exec.Command("git", "-C", pmf, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "x").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	writeStory(t, pmf, "s1", "ACTIVE", "")
	if _, err := pmfStore.Launch(harness.LaunchRequest{Preset: harness.PMF, Target: "e"}); err != nil {
		t.Fatal(err)
	}
	if r := runPush(t, pmf, push, nil); r.out != "" || r.errOut != "" {
		t.Errorf("pmf: %+v", r)
	}
}

func TestRunStateFileThatReadRefusesStillBinds(t *testing.T) {
	dir := pushRepo(t, "feature/x", false)
	if err := os.WriteFile(filepath.Join(dir, harness.StateFile), []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	denied(t, runPush(t, dir, bash("git push origin develop"), nil).out)
	if lines := journalOf(t, dir); len(lines) != 1 {
		t.Errorf("journal: %+v", lines)
	}
}

func TestRunWithoutPushExitsBeforeTheStateFile(t *testing.T) {
	opened := false
	change := func(d *Deps) {
		d.Open = func(string) (harness.StateStore, error) { opened = true; return nil, errors.New("no") }
	}
	for _, command := range []string{"git status", "ls -la", "git commit -m 'x'", ""} {
		if r := runPush(t, t.TempDir(), bash(command), change); r.code != 0 || r.out != "" || r.errOut != "" {
			t.Errorf("%q: %+v", command, r)
		}
	}
	if opened {
		t.Error("state file opened for a command without push")
	}
	if r := runPush(t, t.TempDir(), tool("Bash", ev{}), change); r.out != "" || opened {
		t.Errorf("no command: %+v", r)
	}
}

func TestRunErrorsThatAreNotRefusalsWriteOneLine(t *testing.T) {
	dir := pushRepo(t, "feature/x", true)
	r := runPush(t, dir, bash("git push origin develop"), func(d *Deps) {
		d.Open = func(string) (harness.StateStore, error) { return nil, errors.New("store down") }
	})
	if r.code != 0 || r.out != "" || strings.Count(r.errOut, "\n") != 1 || !strings.Contains(r.errOut, "store down") {
		t.Errorf("%+v", r)
	}
}

func TestRunJournalErrorLeavesTheRefusalAndWritesOneLine(t *testing.T) {
	dir := pushRepo(t, "feature/x", true)
	r := runPush(t, dir, bash("git push origin develop"), func(d *Deps) {
		d.Journal = func(string) (harness.RefusalJournal, error) { return nil, errors.New("journal down") }
	})
	denied(t, r.out)
	if r.code != 0 || strings.Count(r.errOut, "\n") != 1 || !strings.Contains(r.errOut, "journal down") {
		t.Errorf("%+v", r)
	}
	nilJournal := runPush(t, dir, bash("git push origin develop"), func(d *Deps) { d.Journal = nil })
	denied(t, nilJournal.out)
	if nilJournal.errOut != "" {
		t.Errorf("nil journal: %q", nilJournal.errOut)
	}
}

func TestRunOtherToolsAndEventsKeepTheirPath(t *testing.T) {
	dir := pushRepo(t, "feature/x", true)
	if r := runPush(t, dir, tool("Read", ev{"file_path": "git push origin develop"}), nil); r.out != "" || r.errOut != "" {
		t.Errorf("Read tool: %+v", r)
	}
	denied(t, runPush(t, dir, bash("git push origin develop"), nil).out)
	if r := runPush(t, dir, turnEnd(nil), nil); !strings.Contains(r.out, `"decision":"block"`) {
		t.Errorf("Stop no longer guarded: %+v", r)
	}
}

func permissionDenied(extra ev) ev {
	e := ev{"hook_event_name": "PermissionDenied", "tool_name": "Bash", "tool_use_id": "tu1",
		"tool_input": ev{"command": "git push origin develop"}, "reason": "auto mode classifier denied"}
	for k, v := range extra {
		e[k] = v
	}
	return e
}

func TestRunPermissionDeniedAppendsAClassifierLine(t *testing.T) {
	dir := pushRepo(t, "feature/x", true)
	r := runPush(t, dir, permissionDenied(nil), nil)
	silent(t, r.code, r.out, r.errOut)
	lines := journalOf(t, dir)
	if len(lines) != 1 || lines[0].Source != harness.SourceClassifier || lines[0].Tool != "Bash" || lines[0].Command != "git push origin develop" ||
		lines[0].Reason != "auto mode classifier denied" {
		t.Fatalf("journal: %+v", lines)
	}
	if _, err := time.Parse(time.RFC3339, lines[0].Date); err != nil {
		t.Errorf("date %q: %v", lines[0].Date, err)
	}
}

func TestRunPermissionDeniedCommandOfAToolWithoutOne(t *testing.T) {
	dir := pushRepo(t, "feature/x", true)
	runPush(t, dir, permissionDenied(ev{"tool_name": "Write", "tool_input": ev{"file_path": "/x", "content": "a<b"}}), nil)
	lines := journalOf(t, dir)
	if len(lines) != 1 || lines[0].Tool != "Write" || lines[0].Command != `{"content":"a<b","file_path":"/x"}` {
		t.Fatalf("journal: %+v", lines)
	}
}

func TestRunPermissionDeniedWithoutStateFileWritesNothingAndErrorsStaySilentOnStdout(t *testing.T) {
	dir := pushRepo(t, "feature/x", false)
	silent(t, 0, runPush(t, dir, permissionDenied(nil), nil).out, "")
	if _, err := os.Stat(filepath.Join(dir, harness.DeniedFile)); err == nil {
		t.Error("journal written without a state file")
	}
	r := runPush(t, pushRepo(t, "feature/x", true), permissionDenied(nil), func(d *Deps) {
		d.Journal = func(string) (harness.RefusalJournal, error) { return nil, errors.New("journal down") }
	})
	if r.code != 0 || r.out != "" || strings.Count(r.errOut, "\n") != 1 {
		t.Errorf("%+v", r)
	}
	if r := runPush(t, t.TempDir(), permissionDenied(nil), nil); r.code != 0 || r.out != "" {
		t.Errorf("outside a repository: %+v", r)
	}
	if r := runPush(t, dir, permissionDenied(nil), func(d *Deps) { d.Journal = nil }); r.code != 0 || r.out != "" || r.errOut != "" {
		t.Errorf("nil journal: %+v", r)
	}
}

func TestHooksJSONWiresThePushGuardAndTheJournal(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "hooks", "hooks.json"))
	if err != nil {
		t.Fatal(err)
	}
	var conf struct {
		Hooks map[string][]struct {
			Matcher string
			Hooks   []struct {
				Command string
				Args    []string
				Timeout int
			}
		}
	}
	if err := json.Unmarshal(raw, &conf); err != nil {
		t.Fatal(err)
	}
	has := func(event, matcher string) bool {
		for _, e := range conf.Hooks[event] {
			if e.Matcher == matcher && len(e.Hooks) == 1 && e.Hooks[0].Command == "${CLAUDE_PLUGIN_ROOT}/go/bin/rbc" &&
				len(e.Hooks[0].Args) == 1 && e.Hooks[0].Args[0] == "hook" && e.Hooks[0].Timeout == 10 {
				return true
			}
		}
		return false
	}
	if !has("PreToolUse", "Bash|PowerShell") || !has("PermissionDenied", "") || !has("PreToolUse", "AskUserQuestion|SubagentHandback|Agent|SendMessage") {
		t.Errorf("hooks.json: %+v", conf.Hooks)
	}
	failure := conf.Hooks["PostToolUseFailure"]
	if len(failure) != 1 || failure[0].Matcher != "Bash|PowerShell" || len(failure[0].Hooks) != 1 || len(failure[0].Hooks[0].Args) != 2 || failure[0].Hooks[0].Args[1] != "--audit" || failure[0].Hooks[0].Timeout != 10 {
		t.Errorf("PostToolUseFailure: %+v", failure)
	}
}
