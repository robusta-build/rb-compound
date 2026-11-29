package harness

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
)

// GitLabCI reads the CI of a merge request through `glab`, with glab's own login.
type GitLabCI struct {
	Glab string   // executable; empty: `glab` from PATH
	Env  []string // extra entries appended to the inherited environment
}

type glJob struct {
	Name         string `json:"name"`
	Stage        string `json:"stage"`
	Status       string `json:"status"`
	AllowFailure bool   `json:"allow_failure"`
}

// Read maps the jobs of the head pipeline of the merge request of branch to jobs.
func (g GitLabCI) Read(dir, branch string) (CIReading, error) {
	tool := GitLabForge{Glab: g.Glab, Env: g.Env}.tool()
	stdout, err := tool.run(dir, "api", "projects/:id/merge_requests?source_branch="+url.QueryEscape(branch)+
		"&target_branch="+integrationBranch+"&order_by=created_at&sort=desc&per_page=1")
	if err != nil {
		return CIReading{}, err
	}
	var listed []struct {
		IID   int    `json:"iid"`
		State string `json:"state"`
	}
	if json.Unmarshal([]byte(stdout), &listed) != nil {
		return CIReading{}, errors.New("unexpected glab output")
	}
	if len(listed) == 0 {
		return CIReading{}, fmt.Errorf("no merge request found for branch %s", branch)
	}
	if listed[0].State != "opened" {
		return CIReading{}, fmt.Errorf("no open pull request (%s #%d)", strings.ToUpper(listed[0].State), listed[0].IID)
	}
	stdout, err = tool.run(dir, "api", fmt.Sprintf("projects/:id/merge_requests/%d", listed[0].IID))
	if err != nil {
		return CIReading{}, err
	}
	var mr struct {
		SHA          string `json:"sha"`
		HeadPipeline *struct {
			ID  int    `json:"id"`
			SHA string `json:"sha"`
		} `json:"head_pipeline"`
	}
	if json.Unmarshal([]byte(stdout), &mr) != nil {
		return CIReading{}, errors.New("unexpected glab output")
	}
	if mr.HeadPipeline == nil {
		return CIReading{Head: mr.SHA}, nil
	}
	stdout, err = tool.run(dir, "api", "--paginate", fmt.Sprintf("projects/:id/pipelines/%d/jobs?per_page=100", mr.HeadPipeline.ID))
	if err != nil {
		return CIReading{}, err
	}
	jobs, err := decodeJobPages(stdout)
	if err != nil {
		return CIReading{}, errors.New("unexpected glab output")
	}
	reading := CIReading{Head: mr.HeadPipeline.SHA}
	for _, job := range jobs {
		reading.Jobs = append(reading.Jobs, CIJob{job.Stage + " / " + job.Name, job.state()})
	}
	return reading, nil
}

// decodeJobPages reads the sequence of JSON arrays `--paginate` prints, one per page.
func decodeJobPages(text string) ([]glJob, error) {
	decoder := json.NewDecoder(bytes.NewReader([]byte(text)))
	var jobs []glJob
	for {
		var page []glJob
		err := decoder.Decode(&page)
		if errors.Is(err, io.EOF) {
			return jobs, nil
		}
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, page...)
	}
}

func (j glJob) state() CIState {
	switch j.Status {
	case "success", "skipped":
		return CIPass
	case "failed", "manual":
		if j.AllowFailure {
			return CIPass
		}
		if j.Status == "manual" {
			return CIPending
		}
		return CIFail
	case "created", "pending", "running", "preparing", "waiting_for_resource", "scheduled":
		return CIPending
	}
	return CIFail
}
