package harness

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// GitLabForge is the Forge of a GitLab host, through `glab` with glab's own login.
type GitLabForge struct {
	Glab string   // executable; empty: `glab` from PATH
	Env  []string // extra entries appended to the inherited environment
}

func (g GitLabForge) tool() cliTool {
	return cliTool{Name: "glab", Path: g.Glab, PromptEnv: "NO_PROMPT", Env: g.Env}
}

var glSettingOrder = []string{"version", "protected-branch", "pipelines-must-succeed", "admins"}

// Settings reads the version, the project and the protection of develop; GitLab 17.7 or later is required.
func (g GitLabForge) Settings(dir string) []ForgeSetting {
	found := map[string]ForgeSetting{}
	record := func(settings ...ForgeSetting) {
		for _, s := range settings {
			found[s.Name] = s
		}
	}
	record(g.versionSetting(dir)...)
	record(g.pipelineSetting(dir)...)
	record(g.protectionSettings(dir)...)
	var out []ForgeSetting
	for _, name := range glSettingOrder {
		if s, ok := found[name]; ok {
			out = append(out, s)
		}
	}
	return out
}

func (g GitLabForge) versionSetting(dir string) []ForgeSetting {
	stdout, err := g.tool().run(dir, "api", "version")
	if err != nil {
		return unreadableSettings([]string{"version"}, err)
	}
	var body struct {
		Version string `json:"version"`
	}
	if json.Unmarshal([]byte(stdout), &body) != nil || body.Version == "" {
		return unreadableSettings([]string{"version"}, errors.New("unexpected glab output"))
	}
	var major, minor int
	if _, err := fmt.Sscanf(body.Version, "%d.%d", &major, &minor); err != nil {
		return unreadableSettings([]string{"version"}, errors.New("unexpected glab output"))
	}
	if major > 17 || (major == 17 && minor >= 7) {
		return nil
	}
	return []ForgeSetting{{"version", "missing", body.Version + ", need 17.7"}}
}

func (g GitLabForge) pipelineSetting(dir string) []ForgeSetting {
	stdout, err := g.tool().run(dir, "api", "projects/:id")
	if err != nil {
		return unreadableSettings([]string{"pipelines-must-succeed"}, err)
	}
	var project struct {
		OnlyIfPipelineSucceeds *bool `json:"only_allow_merge_if_pipeline_succeeds"`
	}
	if json.Unmarshal([]byte(stdout), &project) != nil || project.OnlyIfPipelineSucceeds == nil {
		return unreadableSettings([]string{"pipelines-must-succeed"}, errors.New("unexpected glab output"))
	}
	if !*project.OnlyIfPipelineSucceeds {
		return []ForgeSetting{{"pipelines-must-succeed", "missing", ""}}
	}
	return nil
}

func (g GitLabForge) protectionSettings(dir string) []ForgeSetting {
	names := []string{"protected-branch", "admins"}
	stdout, err := g.tool().run(dir, "api", "projects/:id/protected_branches/develop")
	if err != nil {
		var call *cliError
		if errors.As(err, &call) && strings.Contains(call.Stderr, "404") {
			return missingSettings(names, map[string]bool{})
		}
		return unreadableSettings(names, err)
	}
	var protection struct {
		PushAccessLevels []struct {
			AccessLevel int `json:"access_level"`
		} `json:"push_access_levels"`
	}
	if json.Unmarshal([]byte(stdout), &protection) != nil {
		return unreadableSettings(names, errors.New("unexpected glab output"))
	}
	noOne := len(protection.PushAccessLevels) > 0
	for _, level := range protection.PushAccessLevels {
		noOne = noOne && level.AccessLevel == 0
	}
	return missingSettings(names, map[string]bool{"protected-branch": true, "admins": noOne})
}

type glMergeRequest struct {
	IID                      int    `json:"iid"`
	WebURL                   string `json:"web_url"`
	TargetBranch             string `json:"target_branch"`
	SHA                      string `json:"sha"`
	DetailedMergeStatus      string `json:"detailed_merge_status"`
	MergeWhenPipelineSucceed bool   `json:"merge_when_pipeline_succeeds"`
}

// OpenPullRequests lists the open merge requests whose source branch is branch, any target.
func (g GitLabForge) OpenPullRequests(dir, branch string) ([]PullRequest, error) {
	stdout, err := g.tool().run(dir, "api", "projects/:id/merge_requests?source_branch="+url.QueryEscape(branch)+"&state=opened")
	if err != nil {
		return nil, err
	}
	var listed []glMergeRequest
	if json.Unmarshal([]byte(stdout), &listed) != nil {
		return nil, errors.New("unexpected glab output")
	}
	out := make([]PullRequest, 0, len(listed))
	for _, l := range listed {
		out = append(out, PullRequest{Number: l.IID, Base: l.TargetBranch, Head: l.SHA,
			Mergeable: strings.ToLower(l.DetailedMergeStatus), AutoMerge: l.MergeWhenPipelineSucceed, URL: l.WebURL})
	}
	return out, nil
}

var glMergeRequestURL = regexp.MustCompile(`https?://\S+/merge_requests/(\d+)`)

// CreatePullRequest runs `glab mr create` to develop, without `--push`.
func (g GitLabForge) CreatePullRequest(dir, branch, title, body string) (PullRequest, error) {
	stdout, err := g.tool().run(dir, "mr", "create", "--source-branch", branch, "--target-branch", integrationBranch,
		"--title", title, "--description", body, "--yes")
	if err != nil {
		return PullRequest{}, err
	}
	match := glMergeRequestURL.FindStringSubmatch(stdout)
	if match == nil {
		return PullRequest{}, errors.New("unexpected glab output")
	}
	number, _ := strconv.Atoi(match[1])
	return PullRequest{Number: number, Base: integrationBranch, URL: match[0]}, nil
}

// EnableAutoMerge arms the merge when the pipeline succeeds, accepted only while the merge request head is head.
func (g GitLabForge) EnableAutoMerge(dir string, number int, head string) error {
	_, err := g.tool().run(dir, "api", "--method", "PUT", fmt.Sprintf("projects/:id/merge_requests/%d/merge", number),
		"-f", "merge_when_pipeline_succeeds=true", "-f", "sha="+head)
	return err
}

// DisableAutoMerge cancels the merge when the pipeline succeeds.
func (g GitLabForge) DisableAutoMerge(dir string, number int) error {
	_, err := g.tool().run(dir, "api", "--method", "POST", fmt.Sprintf("projects/:id/merge_requests/%d/cancel_merge_when_pipeline_succeeds", number))
	return err
}
