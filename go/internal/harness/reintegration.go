package harness

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/robusta-build/rb-compound/go/internal/frontmatter"
)

type ReintegrationReason string

const (
	NoReintegrationKey         ReintegrationReason = "no reintegration key"
	UnreadableReintegrationKey ReintegrationReason = "unreadable reintegration key"
	ReintegrationOlder         ReintegrationReason = "reintegration older than brainstorm"
	StoryUnchanged             ReintegrationReason = "story unchanged since brainstorm"
)

// ReintegrationFailure is one failed fact of one story.
type ReintegrationFailure struct {
	Story      string
	Brainstorm string
	Reason     ReintegrationReason
}

// ErrNotStory is wrapped with the path: missing, a directory, or not *.story.md.
var ErrNotStory = errors.New("not a story")

const storySuffix = ".story.md"

// BrainstormPath is the brainstorm of a story: the same directory, `<name>.brainstorm.md`.
func BrainstormPath(storyPath string) string {
	name := strings.TrimSuffix(filepath.Base(storyPath), storySuffix)
	return filepath.Join(filepath.Dir(storyPath), name+".brainstorm.md")
}

// CheckReintegration returns the failed facts of one story, key fact first; empty means pass.
func CheckReintegration(storyPath string) ([]ReintegrationFailure, error) {
	info, err := os.Stat(storyPath)
	if err != nil || info.IsDir() || !strings.HasSuffix(storyPath, storySuffix) {
		return nil, fmt.Errorf("%w: %s", ErrNotStory, storyPath)
	}
	story, err := os.ReadFile(storyPath)
	if err != nil {
		return nil, err
	}
	brainstormPath := BrainstormPath(storyPath)
	brainstorm, err := os.ReadFile(brainstormPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var failures []ReintegrationFailure
	fail := func(reason ReintegrationReason) {
		failures = append(failures, ReintegrationFailure{Story: storyPath, Brainstorm: brainstormPath, Reason: reason})
	}
	if reason, failed := keyFact(string(story), string(brainstorm)); failed {
		fail(reason)
	}
	if gitProvesUnchanged(storyPath, brainstormPath, string(story)) {
		fail(StoryUnchanged)
	}
	return failures, nil
}

func keyFact(story, brainstorm string) (ReintegrationReason, bool) {
	doc, _, err := frontmatter.Parse(story)
	if err != nil {
		return UnreadableReintegrationKey, true
	}
	key, present := doc.Meta.Get("reintegration")
	if !present {
		return NoReintegrationKey, true
	}
	if _, ok := frontmatter.Validate("story", "reintegration", key); !ok {
		return UnreadableReintegrationKey, true
	}
	if date, ok := brainstormDate(brainstorm); ok && key < date {
		return ReintegrationOlder, true
	}
	return "", false
}

func brainstormDate(text string) (string, bool) {
	body := text
	if doc, _, err := frontmatter.Parse(text); err == nil {
		body = doc.Body
		if v, ok := doc.Meta.Get("lastUpdate"); ok {
			if _, valid := frontmatter.Validate("brainstorm", "lastUpdate", v); valid {
				return v, true
			}
		}
	}
	for _, line := range strings.SplitAfter(body, "\n") {
		if strings.HasPrefix(line, "## ") {
			break
		}
		meta, _, ok := frontmatter.ReadMarker("brainstorm", line)
		if !ok {
			continue
		}
		if v, found := meta.Get("lastUpdate"); found {
			_, valid := frontmatter.Validate("brainstorm", "lastUpdate", v)
			return v, valid
		}
	}
	return "", false
}

// gitProvesUnchanged is true only on proof; every git doubt abstains.
func gitProvesUnchanged(storyPath, brainstormPath, story string) bool {
	dir := filepath.Dir(storyPath)
	storyFile := "./" + filepath.Base(storyPath)
	brainstormFile := "./" + filepath.Base(brainstormPath)
	status, err := runGit(dir, "status", "--porcelain", "--", brainstormFile)
	if err != nil {
		return false
	}
	rev := "HEAD"
	if status == "" {
		rev, err = runGit(dir, "log", "-1", "--format=%H", "--", brainstormFile)
		if err != nil || rev == "" {
			return false
		}
		touching, err := runGit(dir, "log", "-1", "--format=%H", rev, "--", storyFile)
		if err != nil || touching == rev {
			return false
		}
	}
	reference, err := rawGit(dir, "show", rev+":"+storyFile)
	if err != nil {
		return false
	}
	return withoutKey(reference) == withoutKey(story)
}

func rawGit(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	return string(out), err
}

// withoutKey reads line ends as LF and drops the `reintegration` entry of the frontmatter block.
func withoutKey(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.SplitAfter(text, "\n")
	if len(lines) == 0 || lines[0] != "---\n" {
		return text
	}
	var kept []string
	inBlock := true
	for i, line := range lines {
		if i > 0 && line == "---\n" {
			inBlock = false
		}
		if inBlock && strings.HasPrefix(line, "reintegration:") {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "")
}
