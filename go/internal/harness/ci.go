package harness

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type CIState string

const (
	CIPass    CIState = "pass"
	CIFail    CIState = "fail"
	CIPending CIState = "pending"
)

type CIJob struct {
	Name  string
	State CIState
}

type CIReading struct {
	Head string  // the commit the forge ran the CI on
	Jobs []CIJob // empty: no run registered on Head
}

// CIReader reads the CI of the open pull request of branch; any error is an unreadable forge. Never writes.
type CIReader interface {
	Read(dir, branch string) (CIReading, error)
}

// GitHubCI reads the CI of a pull request through `gh`, with gh's own login.
type GitHubCI struct {
	Gh  string   // executable; empty: `gh` from PATH
	Env []string // extra entries appended to the inherited environment
}

type ghRollupItem struct {
	Typename     string `json:"__typename"`
	Name         string `json:"name"`
	WorkflowName string `json:"workflowName"`
	Status       string `json:"status"`
	Conclusion   string `json:"conclusion"`
	Context      string `json:"context"`
	State        string `json:"state"`
}

type ghPullRequest struct {
	Number            int            `json:"number"`
	State             string         `json:"state"`
	HeadRefOid        string         `json:"headRefOid"`
	StatusCheckRollup []ghRollupItem `json:"statusCheckRollup"`
}

// Read runs `gh pr view <branch>` in dir and maps the check runs and status contexts to jobs.
func (g GitHubCI) Read(dir, branch string) (CIReading, error) {
	gh := g.Gh
	if gh == "" {
		path, err := exec.LookPath("gh")
		if err != nil {
			return CIReading{}, errors.New("gh not found")
		}
		gh = path
	}
	cmd := exec.Command(gh, "pr", "view", branch, "--json", "number,state,headRefOid,statusCheckRollup")
	cmd.Dir = dir
	cmd.Env = append(append(os.Environ(), "GH_PROMPT_DISABLED=1"), g.Env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		var notFound *exec.Error
		if errors.As(err, &notFound) {
			return CIReading{}, errors.New("gh not found")
		}
		if line := lastLine(stderr.String()); line != "" {
			return CIReading{}, errors.New(line)
		}
		return CIReading{}, err
	}
	var pr ghPullRequest
	if err := json.Unmarshal(stdout.Bytes(), &pr); err != nil {
		return CIReading{}, errors.New("unexpected gh output")
	}
	if pr.State != "OPEN" {
		return CIReading{}, fmt.Errorf("no open pull request (%s #%d)", pr.State, pr.Number)
	}
	reading := CIReading{Head: pr.HeadRefOid}
	for _, item := range pr.StatusCheckRollup {
		reading.Jobs = append(reading.Jobs, item.job())
	}
	return reading, nil
}

func lastLine(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

func (i ghRollupItem) job() CIJob {
	switch i.Typename {
	case "CheckRun":
		name := i.Name
		if i.WorkflowName != "" {
			name = i.WorkflowName + " / " + i.Name
		}
		return CIJob{name, i.checkRunState()}
	case "StatusContext":
		return CIJob{i.Context, i.contextState()}
	}
	return CIJob{firstNonEmpty(i.Name, i.Context, i.Typename), CIFail}
}

func (i ghRollupItem) checkRunState() CIState {
	switch i.Status {
	case "COMPLETED":
		switch i.Conclusion {
		case "SUCCESS", "SKIPPED", "NEUTRAL":
			return CIPass
		}
		return CIFail
	case "QUEUED", "IN_PROGRESS", "PENDING", "WAITING", "REQUESTED":
		return CIPending
	}
	return CIFail
}

func (i ghRollupItem) contextState() CIState {
	switch i.State {
	case "SUCCESS":
		return CIPass
	case "PENDING", "EXPECTED":
		return CIPending
	}
	return CIFail
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
