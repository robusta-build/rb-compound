package harness

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DeniedFile is the name of the refusal journal at the root of a worktree.
const DeniedFile = ".harness-denied.jsonl"

// RefusalSource says who refused: the auto mode classifier or the push guard.
type RefusalSource string

const (
	SourceClassifier RefusalSource = "classifier"
	SourceGuard      RefusalSource = "guard"
)

// RefusalLine is one refusal; Command is tool_input.command, else tool_input as compact JSON.
type RefusalLine struct {
	Date    string        `json:"date"`
	Source  RefusalSource `json:"source"`
	Tool    string        `json:"tool"`
	Command string        `json:"command"`
	Reason  string        `json:"reason"`
}

// RefusalJournal appends to and reads the refusal journal of one worktree.
type RefusalJournal interface {
	// Append adds one line; no state file at the root: nothing written, nil.
	Append(line RefusalLine) error
	// Read returns the lines in file order; no file: empty. A malformed line: *FieldError "line <n>".
	Read() ([]RefusalLine, error)
}

type journal struct{ root string }

// OpenJournal resolves the worktree root of dir; ErrNotRepository outside a repository.
func OpenJournal(dir string) (RefusalJournal, error) {
	out, err := runGit(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrNotRepository, dir)
	}
	return &journal{root: filepath.FromSlash(out)}, nil
}

func (j *journal) path() string { return filepath.Join(j.root, DeniedFile) }

func (j *journal) Append(line RefusalLine) error {
	if _, err := os.Stat(filepath.Join(j.root, StateFile)); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	if _, err := os.Stat(j.path()); errors.Is(err, os.ErrNotExist) {
		if err := excludeFromGit(j.root, "/"+DeniedFile); err != nil {
			return err
		}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(line); err != nil {
		return err
	}
	f, err := os.OpenFile(j.path(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(buf.Bytes())
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}

func (j *journal) Read() ([]RefusalLine, error) {
	data, err := os.ReadFile(j.path())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var lines []RefusalLine
	for i, text := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(text) == "" {
			continue
		}
		var line RefusalLine
		if err := json.Unmarshal([]byte(text), &line); err != nil {
			return nil, &FieldError{fmt.Sprintf("line %d", i+1), "not a refusal line"}
		}
		lines = append(lines, line)
	}
	return lines, nil
}
