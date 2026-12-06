package harness

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// TidyReason names why a tidy or a push stopped.
type TidyReason string

const (
	TidyOff           TidyReason = "delivery.tidy false"
	NoDelivery        TidyReason = "no explicit delivery"
	ProtectedBranch   TidyReason = "protected branch"
	NotDeliveryBranch TidyReason = "not the delivery branch"
	DirtyWorktree     TidyReason = "dirty worktree"
	NotFixup          TidyReason = "not a fixup"
	Conflict          TidyReason = "conflict"
	TreeDiffers       TidyReason = "tree differs"
	FixupLeft         TidyReason = "fixup left"
	NoRemote          TidyReason = "no remote"
	PushRejected      TidyReason = "push rejected"
)

// TidyFailure is a refused or rolled-back tidy, or a refused push.
type TidyFailure struct {
	Reason     TidyReason
	RolledBack bool     // a rewrite ran and was undone
	Value      string   // protected branch, current and delivery branch, remote, git line
	Detail     []string // paths, or `<short sha> <subject>`, per reason
}

// Tidy is the outcome of TidyRun; After equals Before when nothing was rewritten.
type Tidy struct{ Before, After string }

// Pushed is the outcome of TidyPush.
type Pushed struct{ Remote, Branch, Head string }

// ErrUnknownCommit is returned by CheckTree for a commit git cannot resolve.
var ErrUnknownCommit = errors.New("unknown commit")

// Lines is the stdout of `tidy run` and `tidy push` on failure, line 1 first.
func (f *TidyFailure) Lines() []string {
	verb := "refused"
	if f.RolledBack {
		verb = "rolled back"
	}
	line := verb + ": " + string(f.Reason)
	switch f.Reason {
	case ProtectedBranch, NotDeliveryBranch, NoRemote:
		line += " " + f.Value
	}
	lines := []string{line}
	if f.Reason == PushRejected {
		lines = append(lines, f.Value)
	}
	return append(lines, f.Detail...)
}

func (f *TidyFailure) Error() string { return f.Lines()[0] }

// CheckTree compares the trees of two commits; empty: same tree. Writes nothing.
func CheckTree(dir, before, after string) ([]string, error) {
	top, err := runGit(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrNotRepository, dir)
	}
	trees := make([]string, 2)
	for i, commit := range []string{before, after} {
		if trees[i], err = runGit(top, "rev-parse", "--verify", "--quiet", commit+"^{tree}"); err != nil {
			return nil, fmt.Errorf("%w: %s", ErrUnknownCommit, commit)
		}
	}
	if trees[0] == trees[1] {
		return nil, nil
	}
	out, err := runGit(top, "diff", "--name-only", "--no-renames", before, after)
	if err != nil {
		return nil, fmt.Errorf("git diff: %w", err)
	}
	paths := nonEmptyLines(out)
	sort.Strings(paths)
	return paths, nil
}

// CheckClean lists the tracked paths that differ from HEAD, staged or not, unmerged included, minus the Compound documents of the targets; empty: clean. Writes nothing.
func CheckClean(dir string, targets ...string) ([]string, error) {
	top, err := runGit(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrNotRepository, dir)
	}
	tolerated, err := toleranceOf(dir, top, targets)
	if err != nil {
		return nil, err
	}
	out, err := rawGit(top, "--no-optional-locks", "status", "--porcelain=v1", "-z", "--no-renames", "--untracked-files=no")
	if err != nil {
		return nil, fmt.Errorf("git status: %w", err)
	}
	var paths []string
	for _, entry := range strings.Split(out, "\x00") {
		if len(entry) > 3 && (isUnmerged(entry[:2]) || !tolerated(entry[3:])) {
			paths = append(paths, entry[3:])
		}
	}
	return uniqueSorted(paths), nil
}

func isUnmerged(xy string) bool {
	return strings.Contains(xy, "U") || xy == "AA" || xy == "DD"
}

var compoundSuffixes = []string{".epic.md", ".story.md", ".brainstorm.md", ".design.md", ".fix.md", ".bulk.md"}

var skippedEpicFolders = map[string]bool{"__done": true, "__future": true, "__chore": true}

// toleranceOf is the predicate of the tolerated paths, in the `/` form of git status; a *FieldError when a target is none of a story file, an epic file, an epic folder.
func toleranceOf(dir, top string, targets []string) (func(string) bool, error) {
	var predicates []func(string) bool
	for _, target := range targets {
		rel, err := relativeToTop(dir, top, target)
		if err != nil {
			return nil, &FieldError{"target", fmt.Sprintf("%q: %v", target, err)}
		}
		base := rel[strings.LastIndex(rel, "/")+1:]
		switch {
		case strings.HasSuffix(base, ".story.md"):
			predicates = append(predicates, storyTolerance(top, rel))
		case strings.HasSuffix(base, ".epic.md"):
			predicates = append(predicates, epicTolerance(rel[:len(rel)-len(base)]))
		case holdsEpic(filepath.Join(top, filepath.FromSlash(rel))):
			predicates = append(predicates, epicTolerance(strings.TrimSuffix(rel, "/")+"/"))
		default:
			return nil, &FieldError{"target", fmt.Sprintf("%q is not a story file, an epic file or an epic folder", target)}
		}
	}
	return func(path string) bool {
		for _, ok := range predicates {
			if ok(path) {
				return true
			}
		}
		return false
	}, nil
}

func relativeToTop(dir, top, target string) (string, error) {
	if strings.TrimSpace(target) == "" {
		return "", errors.New("empty")
	}
	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		realDir = dir
	}
	abs := target
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(realDir, target)
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		abs = real
	}
	rel, err := filepath.Rel(top, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", errors.New("outside the repository")
	}
	return filepath.ToSlash(rel), nil
}

func holdsEpic(folder string) bool {
	matches, _ := filepath.Glob(filepath.Join(folder, "*.epic.md"))
	return len(matches) > 0
}

// storyTolerance: the story, its brainstorm and design, and the fix document of its owner.
func storyTolerance(top, storyRel string) func(string) bool {
	folder := storyRel[:strings.LastIndex(storyRel, "/")+1]
	slug := strings.TrimSuffix(storyRel[len(folder):], ".story.md")
	owned := map[string]bool{
		folder + slug + ".story.md":      true,
		folder + slug + ".brainstorm.md": true,
		folder + slug + ".design.md":     true,
		fixOwnerPath(top, folder, slug):  true,
	}
	return func(path string) bool { return owned[path] }
}

// fixOwnerPath is `<epic stem>.fix.md` next to the epic that holds the story folder, else `<slug>.fix.md` in the story folder.
func fixOwnerPath(top, folder, slug string) string {
	parent := parentFolder(folder)
	matches, _ := filepath.Glob(filepath.Join(top, filepath.FromSlash(parent), "*.epic.md"))
	sort.Strings(matches)
	if len(matches) > 0 {
		return parent + strings.TrimSuffix(filepath.Base(matches[0]), ".epic.md") + ".fix.md"
	}
	return folder + slug + ".fix.md"
}

// parentFolder of "a/b/" is "a/"; of "a/" is "".
func parentFolder(folder string) string {
	trimmed := strings.TrimSuffix(folder, "/")
	return trimmed[:strings.LastIndex(trimmed, "/")+1]
}

// epicTolerance: every Compound document under the epic folder, `__done/`, `__future/`, `__chore/` and dotted folders skipped.
func epicTolerance(folder string) func(string) bool {
	return func(path string) bool {
		if !strings.HasPrefix(path, folder) {
			return false
		}
		parts := strings.Split(path[len(folder):], "/")
		for _, part := range parts[:len(parts)-1] {
			if skippedEpicFolders[part] || strings.HasPrefix(part, ".") {
				return false
			}
		}
		for _, suffix := range compoundSuffixes {
			if strings.HasSuffix(parts[len(parts)-1], suffix) {
				return true
			}
		}
		return false
	}
}

// TidyRun absorbs the fixups of base..HEAD; a *TidyFailure leaves HEAD at Before.
func TidyRun(dir string) (Tidy, error) {
	top, state, err := tidyContext(dir)
	if err != nil {
		return Tidy{}, err
	}
	if !state.Delivery.Tidy {
		return Tidy{}, &TidyFailure{Reason: TidyOff}
	}
	if failure := protectedFailure(top); failure != nil {
		return Tidy{}, failure
	}
	if failure := dirtyFailure(top); failure != nil {
		return Tidy{}, failure
	}
	base, err := mergeBase(top, "")
	if err != nil {
		return Tidy{}, err
	}
	commits, err := branchCommits(top, base)
	if err != nil {
		return Tidy{}, err
	}
	head, _ := runGit(top, "rev-parse", "HEAD")
	if bad := subjectsWithPrefix(commits, "squash! ", "amend! "); len(bad) > 0 {
		return Tidy{}, &TidyFailure{Reason: NotFixup, Detail: bad}
	}
	if len(subjectsWithPrefix(commits, "fixup! ")) == 0 {
		return Tidy{Before: head, After: head}, nil
	}
	if _, _, err := gitRun(top, []string{"GIT_SEQUENCE_EDITOR=true"}, "rebase", "-i", "--autosquash", base); err != nil {
		conflicts, _ := runGit(top, "diff", "--name-only", "--diff-filter=U")
		_, _, _ = gitRun(top, nil, "rebase", "--abort")
		return Tidy{}, &TidyFailure{Reason: Conflict, RolledBack: true, Detail: nonEmptyLines(conflicts)}
	}
	if paths, err := CheckTree(top, head, "HEAD"); err != nil || len(paths) > 0 {
		rollback(top, head)
		return Tidy{}, &TidyFailure{Reason: TreeDiffers, RolledBack: true, Detail: paths}
	}
	left, err := branchCommits(top, base)
	if err == nil {
		if remaining := subjectsWithPrefix(left, "fixup! "); len(remaining) > 0 {
			rollback(top, head)
			return Tidy{}, &TidyFailure{Reason: FixupLeft, RolledBack: true, Detail: remaining}
		}
	}
	after, _ := runGit(top, "rev-parse", "HEAD")
	return Tidy{Before: head, After: after}, nil
}

// TidyPush force-pushes the delivery branch with lease; a *TidyFailure pushed nothing.
func TidyPush(dir string) (Pushed, error) {
	top, state, err := tidyContext(dir)
	if err != nil {
		return Pushed{}, err
	}
	if !state.Delivery.Tidy {
		return Pushed{}, &TidyFailure{Reason: TidyOff}
	}
	if strings.TrimSpace(state.Delivery.Branch) == "" {
		return Pushed{}, &TidyFailure{Reason: NoDelivery}
	}
	if failure := protectedFailure(top); failure != nil {
		return Pushed{}, failure
	}
	branch, _ := runGit(top, "symbolic-ref", "--short", "-q", "HEAD")
	if branch != state.Delivery.Branch {
		return Pushed{}, &TidyFailure{Reason: NotDeliveryBranch, Value: branch + ", delivery " + state.Delivery.Branch}
	}
	base, err := mergeBase(top, "")
	if err != nil {
		return Pushed{}, err
	}
	commits, err := branchCommits(top, base)
	if err != nil {
		return Pushed{}, err
	}
	if left := subjectsWithPrefix(commits, "fixup! "); len(left) > 0 {
		return Pushed{}, &TidyFailure{Reason: FixupLeft, Detail: left}
	}
	remote, err := runGit(top, "config", "--get", "branch."+branch+".remote")
	if err != nil || remote == "" {
		remote = "origin"
	}
	if _, err := runGit(top, "remote", "get-url", remote); err != nil {
		return Pushed{}, &TidyFailure{Reason: NoRemote, Value: remote}
	}
	expected, _ := runGit(top, "rev-parse", "--verify", "--quiet", "refs/remotes/"+remote+"/"+branch)
	_, stderr, err := gitRun(top, nil, "push", "--set-upstream", "--force-with-lease="+branch+":"+expected, remote, "HEAD:refs/heads/"+branch)
	if err != nil {
		return Pushed{}, &TidyFailure{Reason: PushRejected, Value: pushRejection(stderr)}
	}
	head, _ := runGit(top, "rev-parse", "HEAD")
	return Pushed{Remote: remote, Branch: branch, Head: head}, nil
}

func tidyContext(dir string) (string, State, error) {
	top, err := runGit(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", State{}, fmt.Errorf("%w: %s", ErrNotRepository, dir)
	}
	top = filepath.FromSlash(top)
	store, err := Open(top)
	if err != nil {
		return "", State{}, err
	}
	state, err := store.Read()
	return top, state, err
}

func protectedFailure(top string) *TidyFailure {
	branch, err := runGit(top, "symbolic-ref", "--short", "-q", "HEAD")
	switch {
	case err != nil || branch == "":
		return &TidyFailure{Reason: ProtectedBranch, Value: "detached HEAD"}
	case branch == "develop" || branch == "main":
		return &TidyFailure{Reason: ProtectedBranch, Value: branch}
	}
	return nil
}

// dirtyFailure reports a tracked change, or a rebase, merge or cherry-pick in progress.
func dirtyFailure(top string) *TidyFailure {
	status, _ := runGit(top, "status", "--short", "--untracked-files=no")
	lines := nonEmptyLines(status)
	for _, marker := range []string{"rebase-merge", "rebase-apply", "MERGE_HEAD", "CHERRY_PICK_HEAD"} {
		path, err := runGit(top, "rev-parse", "--git-path", marker)
		if err != nil {
			continue
		}
		if !filepath.IsAbs(path) {
			path = filepath.Join(top, path)
		}
		if _, err := os.Stat(path); err == nil {
			lines = append(lines, marker+" in progress")
		}
	}
	if len(lines) == 0 {
		return nil
	}
	return &TidyFailure{Reason: DirtyWorktree, Detail: lines}
}

type branchCommit struct{ sha, subject string }

func branchCommits(top, base string) ([]branchCommit, error) {
	out, err := runGit(top, "log", "--format=%H %s", base+"..HEAD")
	if err != nil {
		return nil, fmt.Errorf("git log: %w", err)
	}
	var commits []branchCommit
	for _, line := range nonEmptyLines(out) {
		sha, subject, _ := strings.Cut(line, " ")
		commits = append(commits, branchCommit{sha, subject})
	}
	return commits, nil
}

func subjectsWithPrefix(commits []branchCommit, prefixes ...string) []string {
	var out []string
	for _, c := range commits {
		for _, p := range prefixes {
			if strings.HasPrefix(c.subject, p) {
				out = append(out, c.sha[:7]+" "+c.subject)
				break
			}
		}
	}
	return out
}

func rollback(top, head string) {
	_, _, _ = gitRun(top, nil, "reset", "--hard", "-q", head)
}

func pushRejection(stderr string) string {
	lines := nonEmptyLines(stderr)
	for _, l := range lines {
		if strings.Contains(l, "(stale info)") {
			return "stale info"
		}
	}
	if len(lines) == 0 {
		return "push failed"
	}
	return lines[len(lines)-1]
}

func nonEmptyLines(text string) []string {
	var out []string
	for _, l := range strings.Split(text, "\n") {
		if l = strings.TrimRight(l, "\r"); strings.TrimSpace(l) != "" {
			out = append(out, l)
		}
	}
	return out
}

// gitRun runs git with extra environment entries and returns stdout and stderr.
func gitRun(dir string, env []string, args ...string) (string, string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	return strings.TrimRight(stdout.String(), "\r\n"), stderr.String(), err
}
