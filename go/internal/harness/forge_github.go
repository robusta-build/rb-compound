package harness

import (
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"
)

// GitHubForge is the Forge of github.com, through `gh` with gh's own login.
type GitHubForge struct {
	Gh  string   // executable; empty: `gh` from PATH
	Env []string // extra entries appended to the inherited environment
}

func (g GitHubForge) tool() cliTool {
	return cliTool{Name: "gh", Path: g.Gh, PromptEnv: "GH_PROMPT_DISABLED", Env: g.Env}
}

var ghProtectionSettings = []string{"protected-branch", "required-checks", "admins"}

// Settings reads auto-merge and the classic protection of develop; the rulesets are never read.
func (g GitHubForge) Settings(dir string) []ForgeSetting {
	out := g.autoMergeSetting(dir)
	return append(out, g.protectionSettings(dir)...)
}

func (g GitHubForge) autoMergeSetting(dir string) []ForgeSetting {
	stdout, err := g.tool().run(dir, "api", "repos/{owner}/{repo}")
	if err != nil {
		return unreadableSettings([]string{"auto-merge"}, err)
	}
	var repo struct {
		AllowAutoMerge *bool `json:"allow_auto_merge"`
	}
	switch {
	case json.Unmarshal([]byte(stdout), &repo) != nil:
		return unreadableSettings([]string{"auto-merge"}, errors.New("unexpected gh output"))
	case repo.AllowAutoMerge == nil:
		return unreadableSettings([]string{"auto-merge"}, errors.New("allow_auto_merge absent"))
	case !*repo.AllowAutoMerge:
		return []ForgeSetting{{"auto-merge", "missing", ""}}
	}
	return nil
}

func (g GitHubForge) protectionSettings(dir string) []ForgeSetting {
	stdout, err := g.tool().run(dir, "api", "repos/{owner}/{repo}/branches/develop/protection")
	if err != nil {
		var call *cliError
		if errors.As(err, &call) && strings.Contains(call.Stderr, "HTTP 404") {
			return missingSettings(ghProtectionSettings, map[string]bool{})
		}
		return unreadableSettings(ghProtectionSettings, err)
	}
	var protection struct {
		Reviews *json.RawMessage `json:"required_pull_request_reviews"`
		Checks  *struct {
			Contexts []json.RawMessage `json:"contexts"`
			Checks   []json.RawMessage `json:"checks"`
		} `json:"required_status_checks"`
		EnforceAdmins *struct {
			Enabled bool `json:"enabled"`
		} `json:"enforce_admins"`
	}
	if json.Unmarshal([]byte(stdout), &protection) != nil {
		return unreadableSettings(ghProtectionSettings, errors.New("unexpected gh output"))
	}
	present := map[string]bool{
		"protected-branch": protection.Reviews != nil,
		"required-checks":  protection.Checks != nil && len(protection.Checks.Contexts)+len(protection.Checks.Checks) > 0,
		"admins":           protection.EnforceAdmins != nil && protection.EnforceAdmins.Enabled,
	}
	return missingSettings(ghProtectionSettings, present)
}

// missingSettings lists, in order, the names that are not in present.
func missingSettings(names []string, present map[string]bool) []ForgeSetting {
	var out []ForgeSetting
	for _, name := range names {
		if !present[name] {
			out = append(out, ForgeSetting{name, "missing", ""})
		}
	}
	return out
}

type ghListed struct {
	Number           int             `json:"number"`
	URL              string          `json:"url"`
	BaseRefName      string          `json:"baseRefName"`
	HeadRefOid       string          `json:"headRefOid"`
	MergeStateStatus string          `json:"mergeStateStatus"`
	AutoMergeRequest json.RawMessage `json:"autoMergeRequest"`
}

// OpenPullRequests runs `gh pr list --head <branch> --state open`, any base.
func (g GitHubForge) OpenPullRequests(dir, branch string) ([]PullRequest, error) {
	stdout, err := g.tool().run(dir, "pr", "list", "--head", branch, "--state", "open", "--json",
		"number,url,baseRefName,headRefOid,mergeStateStatus,autoMergeRequest")
	if err != nil {
		return nil, err
	}
	var listed []ghListed
	if json.Unmarshal([]byte(stdout), &listed) != nil {
		return nil, errors.New("unexpected gh output")
	}
	out := make([]PullRequest, 0, len(listed))
	for _, l := range listed {
		armed := len(l.AutoMergeRequest) > 0 && strings.TrimSpace(string(l.AutoMergeRequest)) != "null"
		out = append(out, PullRequest{Number: l.Number, Base: l.BaseRefName, Head: l.HeadRefOid,
			Mergeable: strings.ToLower(l.MergeStateStatus), AutoMerge: armed, URL: l.URL})
	}
	return out, nil
}

var ghPullURL = regexp.MustCompile(`https?://\S+/pull/(\d+)`)

// CreatePullRequest runs `gh pr create --base develop --head <branch>`, which pushes nothing.
func (g GitHubForge) CreatePullRequest(dir, branch, title, body string) (PullRequest, error) {
	stdout, err := g.tool().run(dir, "pr", "create", "--base", integrationBranch, "--head", branch, "--title", title, "--body", body)
	if err != nil {
		return PullRequest{}, err
	}
	match := ghPullURL.FindStringSubmatch(stdout)
	if match == nil {
		return PullRequest{}, errors.New("unexpected gh output")
	}
	number, _ := strconv.Atoi(match[1])
	return PullRequest{Number: number, Base: integrationBranch, URL: match[0]}, nil
}

// EnableAutoMerge runs `gh pr merge <n> --auto --merge --match-head-commit <head>`.
func (g GitHubForge) EnableAutoMerge(dir string, number int, head string) error {
	_, err := g.tool().run(dir, "pr", "merge", strconv.Itoa(number), "--auto", "--merge", "--match-head-commit", head)
	return err
}

// DisableAutoMerge runs `gh pr merge <n> --disable-auto`.
func (g GitHubForge) DisableAutoMerge(dir string, number int) error {
	_, err := g.tool().run(dir, "pr", "merge", strconv.Itoa(number), "--disable-auto")
	return err
}
