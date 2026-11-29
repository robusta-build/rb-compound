package harness

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type ForgeKind string

const (
	ForgeGitHub ForgeKind = "github"
	ForgeGitLab ForgeKind = "gitlab"
)

// ForgeSetting is one missing or unreadable setting of the integration branch.
type ForgeSetting struct {
	Name   string // auto-merge, protected-branch, required-checks, admins, version, pipelines-must-succeed
	State  string // "missing" | "unreadable"
	Detail string
}

// PullRequest is a pull request of GitHub or a merge request of GitLab.
type PullRequest struct {
	Number    int // GitLab: the iid
	Base      string
	Head      string // head sha on the forge
	Mergeable string // lowercase, the forge's word
	AutoMerge bool   // an auto-merge is armed
	URL       string
}

type ForgeOutcome string

const (
	Opened    ForgeOutcome = "opened"
	Reused    ForgeOutcome = "reused"
	Requested ForgeOutcome = "requested"
	Armed     ForgeOutcome = "armed"
	Cancelled ForgeOutcome = "cancelled"
	NotArmed  ForgeOutcome = "not armed"
)

// ForgeResult is the outcome of a forge command and the pull request it concerns.
type ForgeResult struct {
	Outcome ForgeOutcome
	PR      PullRequest
}

type ForgeReason string

const (
	ForgeNoDelivery        ForgeReason = "no explicit delivery"
	ForgeProtectedBranch   ForgeReason = "protected branch"
	ForgeNotDeliveryBranch ForgeReason = "not the delivery branch"
	ForgeOtherBase         ForgeReason = "other base"
	ForgeNoOpenPullRequest ForgeReason = "no open pull request"
	ForgeHeadDiffers       ForgeReason = "head differs"
	ForgeMergeableNow      ForgeReason = "mergeable now"
	ForgeError             ForgeReason = "forge error"
)

// ForgeFailure is a refused forge command; nothing was written on the forge for the guard reasons.
type ForgeFailure struct {
	Reason ForgeReason
	Value  string
}

type ForgeInput struct {
	Dir   string    // any directory of the worktree
	Kind  ForgeKind // empty: DetectForge(Dir)
	Epic  string    // OpenPullRequest only; empty: the epic of the branch
	Forge Forge     // nil: GitHubForge{} or GitLabForge{} after Kind; set: used as is, no detection
}

// Forge reads and writes one forge through its CLI, against the integration branch develop.
// A process or decode error is an error, never a pass; no method pushes or merges.
type Forge interface {
	// Settings lists each missing or unreadable setting; never writes, never fails.
	Settings(dir string) []ForgeSetting
	// OpenPullRequests lists the open pull requests whose head is branch, any base.
	OpenPullRequests(dir, branch string) ([]PullRequest, error)
	CreatePullRequest(dir, branch, title, body string) (PullRequest, error)
	// EnableAutoMerge arms a merge commit of number, accepted only while the forge head is head.
	EnableAutoMerge(dir string, number int, head string) error
	DisableAutoMerge(dir string, number int) error
}

var (
	ErrNoOrigin     = errors.New("no remote origin")
	ErrUnknownForge = errors.New("unknown forge host")
)

const integrationBranch = "develop"

// Line is `<name>: <state>[ <detail>]`.
func (s ForgeSetting) Line() string {
	line := s.Name + ": " + s.State
	if s.Detail != "" {
		line += " " + s.Detail
	}
	return line
}

// Line is `<outcome> #<n> <url>` for opened and reused, `<outcome> #<n> <mergeable>` otherwise.
func (r ForgeResult) Line() string {
	last := r.PR.Mergeable
	if r.Outcome == Opened || r.Outcome == Reused {
		last = r.PR.URL
	}
	return fmt.Sprintf("%s #%d %s", r.Outcome, r.PR.Number, last)
}

// Error is `refused: <reason>[ <value>]`.
func (f *ForgeFailure) Error() string {
	line := "refused: " + string(f.Reason)
	if f.Value != "" {
		line += " " + f.Value
	}
	return strings.Join(strings.Fields(line), " ")
}

// DetectForge reads the host of the remote origin: github.com is GitHub, a host containing gitlab is GitLab.
func DetectForge(dir string) (ForgeKind, error) {
	top, err := runGit(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", fmt.Errorf("%w: %s", ErrNotRepository, dir)
	}
	remote, err := runGit(top, "remote", "get-url", "origin")
	if err != nil || remote == "" {
		return "", ErrNoOrigin
	}
	host := hostOf(remote)
	switch {
	case host == "github.com":
		return ForgeGitHub, nil
	case strings.Contains(host, "gitlab"):
		return ForgeGitLab, nil
	}
	return "", fmt.Errorf("%w %s", ErrUnknownForge, firstNonEmpty(host, remote))
}

// hostOf is the lowercase host of `https://host/…`, `ssh://user@host:port/…` or `user@host:path`.
func hostOf(remote string) string {
	if strings.Contains(remote, "://") {
		if u, err := url.Parse(remote); err == nil {
			return strings.ToLower(u.Hostname())
		}
		return ""
	}
	_, afterUser, hasUser := strings.Cut(remote, "@")
	if !hasUser {
		afterUser = remote
	}
	host, _, hasPath := strings.Cut(afterUser, ":")
	if !hasPath {
		return ""
	}
	return strings.ToLower(host)
}

func forgeOfKind(kind ForgeKind) Forge {
	if kind == ForgeGitLab {
		return GitLabForge{}
	}
	return GitHubForge{}
}

// CheckForge lists every missing or unreadable setting of develop for the kind given, else the detected one; writes nothing.
func CheckForge(in ForgeInput) ([]ForgeSetting, error) {
	top, err := runGit(in.Dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrNotRepository, in.Dir)
	}
	forge := in.Forge
	if forge == nil {
		kind := in.Kind
		if kind == "" {
			if kind, err = DetectForge(top); err != nil {
				return nil, err
			}
		}
		forge = forgeOfKind(kind)
	}
	return forge.Settings(top), nil
}

type forgeContext struct {
	top, branch, head string
	forge             Forge
}

// forgeGuard checks the delivery before any forge call: an explicit delivery, HEAD on its branch, never a protected one.
func forgeGuard(in ForgeInput) (forgeContext, error) {
	top, state, err := tidyContext(in.Dir)
	if err != nil {
		return forgeContext{}, err
	}
	delivery := strings.TrimSpace(state.Delivery.Branch)
	if delivery == "" {
		return forgeContext{}, &ForgeFailure{Reason: ForgeNoDelivery}
	}
	branch, _ := runGit(top, "symbolic-ref", "--short", "-q", "HEAD")
	switch branch {
	case "":
		return forgeContext{}, &ForgeFailure{Reason: ForgeProtectedBranch, Value: "detached HEAD"}
	case "develop", "main", "master":
		return forgeContext{}, &ForgeFailure{Reason: ForgeProtectedBranch, Value: branch}
	}
	if branch != delivery {
		return forgeContext{}, &ForgeFailure{Reason: ForgeNotDeliveryBranch, Value: branch + ", delivery " + delivery}
	}
	forge := in.Forge
	if forge == nil {
		kind := in.Kind
		if kind == "" {
			if kind, err = DetectForge(top); err != nil {
				return forgeContext{}, err
			}
		}
		forge = forgeOfKind(kind)
	}
	head, _ := runGit(top, "rev-parse", "HEAD")
	return forgeContext{top, branch, head, forge}, nil
}

func forgeError(err error) *ForgeFailure {
	return &ForgeFailure{Reason: ForgeError, Value: err.Error()}
}

// OpenPullRequest reuses the open pull request of the branch to develop, else opens one with the title of the epic.
func OpenPullRequest(in ForgeInput) (ForgeResult, error) {
	ctx, err := forgeGuard(in)
	if err != nil {
		return ForgeResult{}, err
	}
	epicFile, display, err := resolveEpic(BoundariesInput{Dir: in.Dir, Epic: in.Epic}, ctx.top)
	if err != nil {
		return ForgeResult{}, err
	}
	title, err := epicTitle(epicFile)
	if err != nil {
		return ForgeResult{}, err
	}
	open, err := ctx.forge.OpenPullRequests(ctx.top, ctx.branch)
	if err != nil {
		return ForgeResult{}, forgeError(err)
	}
	if pr, found := pullRequestTo(open, integrationBranch); found {
		return ForgeResult{Reused, pr}, nil
	}
	if len(open) > 0 {
		return ForgeResult{}, &ForgeFailure{Reason: ForgeOtherBase, Value: fmt.Sprintf("%s #%d", open[0].Base, open[0].Number)}
	}
	body := "Epic: " + filepath.ToSlash(display) + "\nHead: " + ctx.head
	pr, err := ctx.forge.CreatePullRequest(ctx.top, ctx.branch, title, body)
	if err != nil {
		return ForgeResult{}, forgeError(err)
	}
	return ForgeResult{Opened, pr}, nil
}

// RequestAutoMerge arms the auto-merge of the open pull request to develop for HEAD; never merges, never pushes.
func RequestAutoMerge(in ForgeInput) (ForgeResult, error) {
	ctx, pr, err := openPullRequestToDevelop(in)
	if err != nil {
		return ForgeResult{}, err
	}
	if pr.Head != ctx.head {
		return ForgeResult{}, &ForgeFailure{Reason: ForgeHeadDiffers, Value: pr.Head + ", head " + ctx.head}
	}
	if pr.AutoMerge {
		return ForgeResult{Armed, pr}, nil
	}
	mergeableNow := &ForgeFailure{Reason: ForgeMergeableNow, Value: fmt.Sprintf("#%d", pr.Number)}
	switch pr.Mergeable {
	case "clean", "has_hooks", "unstable":
		return ForgeResult{}, mergeableNow
	}
	if err := ctx.forge.EnableAutoMerge(ctx.top, pr.Number, ctx.head); err != nil {
		var call *cliError
		if errors.As(err, &call) && (strings.Contains(call.Stderr, "clean status") || strings.Contains(call.Stderr, "unstable status")) {
			return ForgeResult{}, mergeableNow
		}
		return ForgeResult{}, forgeError(err)
	}
	after, err := reread(ctx, pr)
	return ForgeResult{Requested, after}, err
}

// CancelAutoMerge disarms the auto-merge of the open pull request to develop, whatever its head.
func CancelAutoMerge(in ForgeInput) (ForgeResult, error) {
	ctx, pr, err := openPullRequestToDevelop(in)
	if err != nil {
		return ForgeResult{}, err
	}
	if !pr.AutoMerge {
		return ForgeResult{NotArmed, pr}, nil
	}
	if err := ctx.forge.DisableAutoMerge(ctx.top, pr.Number); err != nil {
		return ForgeResult{}, forgeError(err)
	}
	after, err := reread(ctx, pr)
	return ForgeResult{Cancelled, after}, err
}

func openPullRequestToDevelop(in ForgeInput) (forgeContext, PullRequest, error) {
	ctx, err := forgeGuard(in)
	if err != nil {
		return ctx, PullRequest{}, err
	}
	open, err := ctx.forge.OpenPullRequests(ctx.top, ctx.branch)
	if err != nil {
		return ctx, PullRequest{}, forgeError(err)
	}
	pr, found := pullRequestTo(open, integrationBranch)
	if !found {
		return ctx, PullRequest{}, &ForgeFailure{Reason: ForgeNoOpenPullRequest}
	}
	return ctx, pr, nil
}

// reread lists the pull requests again; a number no longer listed was merged by the forge.
func reread(ctx forgeContext, before PullRequest) (PullRequest, error) {
	open, err := ctx.forge.OpenPullRequests(ctx.top, ctx.branch)
	if err != nil {
		return PullRequest{}, forgeError(err)
	}
	for _, pr := range open {
		if pr.Number == before.Number {
			return pr, nil
		}
	}
	before.Mergeable = "merged"
	return before, nil
}

func pullRequestTo(list []PullRequest, base string) (PullRequest, bool) {
	for _, pr := range list {
		if pr.Base == base {
			return pr, true
		}
	}
	return PullRequest{}, false
}

// epicTitle is the first `# ` line after the frontmatter, without `# `.
func epicTitle(file string) (string, error) {
	text, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	lines := strings.Split(strings.ReplaceAll(string(text), "\r\n", "\n"), "\n")
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		for i := 1; i < len(lines); i++ {
			if strings.TrimSpace(lines[i]) == "---" {
				lines = lines[i+1:]
				break
			}
		}
	}
	for _, line := range lines {
		if title, found := strings.CutPrefix(line, "# "); found && strings.TrimSpace(title) != "" {
			return strings.TrimSpace(title), nil
		}
	}
	return "", fmt.Errorf("%w: no title in %s", ErrNotEpic, file)
}

// cliError is a failed forge process: Line is the last stderr line, Stderr the whole text.
type cliError struct{ Line, Stderr string }

func (e *cliError) Error() string { return e.Line }

// cliTool runs gh or glab without shell, prompts disabled, with the CLI's own login.
type cliTool struct {
	Name      string // gh | glab
	Path      string // empty: Name from PATH
	PromptEnv string // GH_PROMPT_DISABLED | NO_PROMPT
	Env       []string
}

func (t cliTool) run(dir string, args ...string) (string, error) {
	path := t.Path
	if path == "" {
		found, err := exec.LookPath(t.Name)
		if err != nil {
			return "", errors.New(t.Name + " not found")
		}
		path = found
	}
	cmd := exec.Command(path, args...)
	cmd.Dir = dir
	cmd.Env = append(append(os.Environ(), t.PromptEnv+"=1"), t.Env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		var notFound *exec.Error
		if errors.As(err, &notFound) {
			return "", errors.New(t.Name + " not found")
		}
		line := lastLine(stderr.String())
		if line == "" {
			line = err.Error()
		}
		return stdout.String(), &cliError{Line: line, Stderr: stderr.String()}
	}
	return stdout.String(), nil
}

// unreadableSettings turns the failure of a read into the detail of an unreadable setting.
func unreadableSettings(names []string, err error) []ForgeSetting {
	out := make([]ForgeSetting, 0, len(names))
	for _, name := range names {
		out = append(out, ForgeSetting{name, "unreadable", err.Error()})
	}
	return out
}
