package harness

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// VerdictFile is the verdict of the review, at the root of a worktree, never committed.
const VerdictFile = ".harness-verdict.json"

const verdictVersion = 1

type VerdictResult string

const (
	VerdictPass VerdictResult = "pass"
	VerdictFail VerdictResult = "fail"
)

type VerdictGap struct {
	What     string `json:"what"`
	Evidence string `json:"evidence"`
	Story    string `json:"story,omitempty"`
	AC       string `json:"ac,omitempty"`
}

type Judgement struct {
	Result VerdictResult `json:"result"`
	Gaps   []VerdictGap  `json:"gaps"`
}

type Verdict struct {
	Version    int       `json:"version"`
	Head       string    `json:"head"`
	Written    string    `json:"written"`
	Conformity Judgement `json:"conformity"`
	Quality    Judgement `json:"quality"`
}

type VerdictState string

const (
	VerdictMissing VerdictState = "missing"
	VerdictStale   VerdictState = "stale"
	VerdictFailed  VerdictState = "fail"
	VerdictPassed  VerdictState = "pass"
)

type VerdictCheck struct {
	State   VerdictState
	Verdict *Verdict // nil when missing
	Head    string   // current HEAD
	Invalid string   // the field error when the file is out of shape
}

// verdictInput is what the reviewer hands: the two judgements, nothing stamped.
type verdictInput struct {
	Conformity *Judgement `json:"conformity"`
	Quality    *Judgement `json:"quality"`
}

// WriteVerdict validates the judgements read from input, stamps HEAD and now, and writes the verdict file atomically.
func WriteVerdict(dir string, input io.Reader, now time.Time) (Verdict, error) {
	data, err := io.ReadAll(input)
	if err != nil {
		return Verdict{}, err
	}
	var in verdictInput
	if err := decodeStrict(data, &in); err != nil {
		return Verdict{}, err
	}
	verdict := Verdict{Version: verdictVersion, Written: stamp(now)}
	if in.Conformity != nil {
		verdict.Conformity = *in.Conformity
	}
	if in.Quality != nil {
		verdict.Quality = *in.Quality
	}
	if err := validateJudgements(in.Conformity, in.Quality); err != nil {
		return Verdict{}, err
	}
	top, head, err := headOfWorktree(dir)
	if err != nil {
		return Verdict{}, err
	}
	verdict.Head = head
	out, _ := json.MarshalIndent(verdict, "", "  ")
	if err := excludeFromGit(top, "/"+VerdictFile); err != nil {
		return Verdict{}, err
	}
	return verdict, writeAtomic(filepath.Join(top, VerdictFile), append(out, '\n'))
}

func decodeStrict(data []byte, into any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		return decodeError(err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return &FieldError{"json", "data after the top-level value"}
	}
	return nil
}

func validateJudgements(conformity, quality *Judgement) error {
	for _, j := range []struct {
		name  string
		value *Judgement
	}{{"conformity", conformity}, {"quality", quality}} {
		field := "verdict." + j.name
		if j.value == nil {
			return &FieldError{field, "required"}
		}
		switch {
		case j.value.Result != VerdictPass && j.value.Result != VerdictFail:
			return &FieldError{field + ".result", "must be pass or fail"}
		case j.value.Result == VerdictFail && len(j.value.Gaps) == 0:
			return &FieldError{field + ".gaps", "a fail has at least one gap"}
		case j.value.Result == VerdictPass && len(j.value.Gaps) > 0:
			return &FieldError{field + ".gaps", "a pass has no gap"}
		}
		for i, gap := range j.value.Gaps {
			switch {
			case strings.TrimSpace(gap.What) == "":
				return &FieldError{fmt.Sprintf("%s.gaps[%d].what", field, i), "must not be blank"}
			case strings.TrimSpace(gap.Evidence) == "":
				return &FieldError{fmt.Sprintf("%s.gaps[%d].evidence", field, i), "must not be blank"}
			}
		}
	}
	return nil
}

func headOfWorktree(dir string) (top, head string, err error) {
	top, err = runGit(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", "", fmt.Errorf("%w: %s", ErrNotRepository, dir)
	}
	head, err = runGit(top, "rev-parse", "--verify", "--quiet", "HEAD")
	if err != nil || head == "" {
		return "", "", fmt.Errorf("%w: no commit on HEAD", ErrNotRepository)
	}
	return top, head, nil
}

// CheckVerdict reads the verdict file and compares its head with HEAD; it never writes.
func CheckVerdict(dir string) (VerdictCheck, error) {
	top, head, err := headOfWorktree(dir)
	if err != nil {
		return VerdictCheck{}, err
	}
	check := VerdictCheck{State: VerdictMissing, Head: head}
	data, err := os.ReadFile(filepath.Join(top, VerdictFile))
	if errors.Is(err, os.ErrNotExist) {
		return check, nil
	}
	if err != nil {
		return VerdictCheck{}, err
	}
	verdict, err := decodeVerdict(data)
	if err != nil {
		check.Invalid = err.Error()
		return check, nil
	}
	check.Verdict = &verdict
	switch {
	case verdict.Head != head:
		check.State = VerdictStale
	case verdict.Conformity.Result == VerdictFail || verdict.Quality.Result == VerdictFail:
		check.State = VerdictFailed
	default:
		check.State = VerdictPassed
	}
	return check, nil
}

func decodeVerdict(data []byte) (Verdict, error) {
	var verdict Verdict
	if err := decodeStrict(data, &verdict); err != nil {
		return Verdict{}, err
	}
	switch {
	case verdict.Version != verdictVersion:
		return Verdict{}, &FieldError{"verdict.version", "must be 1"}
	case strings.TrimSpace(verdict.Head) == "":
		return Verdict{}, &FieldError{"verdict.head", "must not be blank"}
	}
	return verdict, validateJudgements(&verdict.Conformity, &verdict.Quality)
}

// Lines is the stdout of `check verdict`, empty for VerdictPassed.
func (c VerdictCheck) Lines() []string {
	switch c.State {
	case VerdictMissing:
		if c.Invalid != "" {
			return []string{"missing", "invalid: " + c.Invalid}
		}
		return []string{"missing"}
	case VerdictStale:
		return []string{"stale", "reviewed " + c.Verdict.Head + ", head " + c.Head}
	case VerdictFailed:
		lines := []string{"fail"}
		for _, j := range []struct {
			name  string
			value Judgement
		}{{"conformity", c.Verdict.Conformity}, {"quality", c.Verdict.Quality}} {
			for _, gap := range j.value.Gaps {
				lines = append(lines, j.name+": "+gap.line())
			}
		}
		return lines
	}
	return nil
}

func (g VerdictGap) line() string {
	var prefix string
	if g.Story != "" {
		prefix += g.Story + " "
	}
	if g.AC != "" {
		prefix += g.AC + ": "
	}
	return prefix + g.What + " (" + g.Evidence + ")"
}
