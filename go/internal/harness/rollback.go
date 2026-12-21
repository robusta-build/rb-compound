// Rollback tag of a PMF state — the lightweight local tag pmf/<epic>/avant set by Launch.
//
// Design: features/__done/harness-tuning/__done/modes-presets/modes-presets.design.md
// Requirements: R-MODESPRESETS-21, R-MODESPRESETS-22, R-MODESPRESETS-23, R-MODESPRESETS-25
package harness

import (
	"fmt"
	"strings"
)

type LaunchRefusalReason string

const (
	DetachedHead LaunchRefusalReason = "detached HEAD"
	NoCommit     LaunchRefusalReason = "no commit on HEAD"
	TagExists    LaunchRefusalReason = "tag exists"
)

// LaunchRefusal is the error of a launch refused before any write.
type LaunchRefusal struct {
	Reason LaunchRefusalReason
	Tag    string // set for TagExists
}

func (e *LaunchRefusal) Error() string {
	switch e.Reason {
	case DetachedHead:
		return "detached HEAD: pmf needs a current branch"
	case TagExists:
		return fmt.Sprintf("tag %s exists: git tag -d %s to launch again", e.Tag, e.Tag)
	}
	return string(e.Reason)
}

// RollbackTag is the tag name of an epic: pmf/<epic>/avant.
func RollbackTag(epic string) string { return "pmf/" + epic + "/avant" }

// checkLaunchRequest refuses an unknown preset, a target that is not exactly one story or epic, pmf on a story, and a target that makes no tag name.
func checkLaunchRequest(dir string, req LaunchRequest) error {
	if req.Preset != ATW && req.Preset != PMF {
		return &FieldError{"preset", fmt.Sprintf("must be atw or pmf, got %q", req.Preset)}
	}
	if strings.TrimSpace(req.Target) == "" {
		return &FieldError{"target", "required"}
	}
	kind, _, err := resolveTarget(dir, req.Target)
	if err != nil {
		return err
	}
	if req.Preset == ATW {
		return nil
	}
	if kind != epicTarget {
		return &FieldError{"target", "pmf runs an epic"}
	}
	if _, err := runGit(dir, "check-ref-format", "refs/tags/"+RollbackTag(req.Target)); err != nil {
		return &FieldError{"target", fmt.Sprintf("%q makes no valid tag name", req.Target)}
	}
	if _, err := runGit(dir, "symbolic-ref", "--quiet", "HEAD"); err != nil {
		return &LaunchRefusal{Reason: DetachedHead}
	}
	if _, err := runGit(dir, "rev-parse", "--verify", "--quiet", "HEAD"); err != nil {
		return &LaunchRefusal{Reason: NoCommit}
	}
	return nil
}

func tagExists(dir, tag string) bool {
	_, err := runGit(dir, "rev-parse", "--verify", "--quiet", "refs/tags/"+tag)
	return err == nil
}

func trackedChanges(dir string) bool {
	out, err := runGit(dir, "status", "--porcelain", "--untracked-files=no")
	return err == nil && out != ""
}

// setTag creates the lightweight tag on HEAD; a tag that appeared meanwhile is a refusal.
func setTag(dir, tag string) error {
	if _, err := runGit(dir, "tag", tag); err != nil {
		if tagExists(dir, tag) {
			return &LaunchRefusal{Reason: TagExists, Tag: tag}
		}
		return fmt.Errorf("tag %s: %w", tag, err)
	}
	return nil
}

func deleteTag(dir, tag string) { _, _ = runGit(dir, "tag", "-d", tag) }
