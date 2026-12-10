package harness

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/frontmatter"
)

type ResolvedReason string

const (
	NoResolvedKey         ResolvedReason = "no resolved key"
	UnreadableResolvedKey ResolvedReason = "unreadable resolved key"
	ResolvedOlder         ResolvedReason = "resolved older than brainstorm"
	NoGitHistory          ResolvedReason = "no git history"
	StoryUnchanged        ResolvedReason = "story unchanged since brainstorm"
)

// ResolvedFailure is one failed fact of one story.
type ResolvedFailure struct {
	Story      string
	Brainstorm string
	Reason     ResolvedReason
}

// ErrNotStory is wrapped with the path: missing, a directory, or not *.story.md.
var ErrNotStory = errors.New("not a story")

const storySuffix = ".story.md"

// BrainstormPath is the brainstorm of a story: the same directory, `<name>.brainstorm.md`.
func BrainstormPath(storyPath string) string {
	name := strings.TrimSuffix(filepath.Base(storyPath), storySuffix)
	return filepath.Join(filepath.Dir(storyPath), name+".brainstorm.md")
}

// CheckResolved returns the failed facts of one story, in reason order; empty means pass.
func CheckResolved(storyPath string) ([]ResolvedFailure, error) {
	info, err := os.Stat(storyPath)
	if err != nil || info.IsDir() || !strings.HasSuffix(storyPath, storySuffix) {
		return nil, fmt.Errorf("%w: %s", ErrNotStory, storyPath)
	}
	story, err := os.ReadFile(storyPath)
	if err != nil {
		return nil, err
	}
	brainstormPath := BrainstormPath(storyPath)
	if _, err := os.Stat(brainstormPath); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var failures []ResolvedFailure
	fail := func(reason ResolvedReason) {
		failures = append(failures, ResolvedFailure{Story: storyPath, Brainstorm: brainstormPath, Reason: reason})
	}
	key, keyReason := resolvedKey(string(story))
	if keyReason != "" {
		fail(keyReason)
	}
	dir, brainstormFile := filepath.Dir(storyPath), "./"+filepath.Base(brainstormPath)
	date, dirty, ok := brainstormDate(dir, brainstormFile)
	if !ok {
		fail(NoGitHistory)
		return failures, nil
	}
	if keyReason == "" && key < date {
		fail(ResolvedOlder)
	}
	if gitProvesUnchanged(dir, "./"+filepath.Base(storyPath), brainstormFile, dirty, string(story)) {
		fail(StoryUnchanged)
	}
	return failures, nil
}

// resolvedKey is the date of the key, or the reason it fails.
func resolvedKey(story string) (string, ResolvedReason) {
	doc, _, err := frontmatter.Parse(story)
	if err != nil {
		return "", UnreadableResolvedKey
	}
	key, present := doc.Meta.Lookup("resolved")
	if !present {
		return "", NoResolvedKey
	}
	if _, ok := frontmatter.Validate("story", "resolved", key); !ok {
		return "", UnreadableResolvedKey
	}
	return key, ""
}

// brainstormDate is today for a brainstorm git lists as changed or never committed, else its last commit date; ok is false without a working git.
func brainstormDate(dir, brainstormFile string) (date string, dirty, ok bool) {
	today := time.Now().Format("2006-01-02")
	status, err := runGit(dir, "status", "--porcelain", "--", brainstormFile)
	if err != nil {
		return "", false, false
	}
	if status != "" {
		return today, true, true
	}
	committed, err := runGit(dir, "log", "-1", "--format=%cs", "--", brainstormFile)
	if err != nil || committed == "" {
		return today, false, true
	}
	return committed, false, true
}

// gitProvesUnchanged is true only on proof; every git doubt abstains.
func gitProvesUnchanged(dir, storyFile, brainstormFile string, dirty bool, story string) bool {
	rev := "HEAD"
	var err error
	if !dirty {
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

// withoutKey reads line ends as LF and drops the entries of every name of `resolved` from the frontmatter block.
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
		if inBlock && isResolvedLine(line) {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "")
}

func isResolvedLine(line string) bool {
	for _, name := range frontmatter.Aliases("resolved") {
		if strings.HasPrefix(line, name+":") {
			return true
		}
	}
	return false
}
