package harness

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// StateFile is the name of the state file at the root of a worktree.
const StateFile = ".harness-state.json"

const schemaVersion = 1

type Preset string

const (
	ATW Preset = "atw"
	PMF Preset = "pmf"
)

type Counter string

const (
	FixRounds      Counter = "fixRounds"
	HookRelaunches Counter = "hookRelaunches"
)

type Stop struct {
	Motive StopMotive `json:"motive"`
	Detail string     `json:"detail"`
}

type Settings struct {
	RloqAnswer  string `json:"rloqAnswer"`
	StopRight   string `json:"stopRight"`
	WorkBranch  string `json:"workBranch"`
	PullRequest bool   `json:"pullRequest"`
	Review      string `json:"review"`
}

type Delivery struct {
	Branch string `json:"branch"`
	Merge  string `json:"merge"`
	Tidy   bool   `json:"tidy"`
}

type Budgets struct {
	FixRounds      int `json:"fixRounds"`
	HookRelaunches int `json:"hookRelaunches"`
	Minutes        int `json:"minutes"`
}

type Counters struct {
	FixRounds      int `json:"fixRounds"`
	HookRelaunches int `json:"hookRelaunches"`
}

// State is the content of the state file; the field order is the file order.
type State struct {
	Version  int      `json:"version"`
	Presets  []string `json:"presets"`
	Batch    string   `json:"batch"`
	Settings Settings `json:"settings"`
	Delivery Delivery `json:"delivery"`
	Budgets  Budgets  `json:"budgets"`
	Counters Counters `json:"counters"`
	Stop     *Stop    `json:"stop"`
	Finished bool     `json:"finished"`
}

// FieldError names the faulty field by its JSON path.
type FieldError struct {
	Field  string
	Reason string
}

func (e *FieldError) Error() string { return e.Field + ": " + e.Reason }

var (
	ErrAbsent          = errors.New("no state file")
	ErrNotRepository   = errors.New("not a git repository")
	ErrBudgetExhausted = errors.New("budget exhausted")
	ErrLocked          = errors.New("state file locked")
)

// Enforced is true when the state binds the Boss: not finished and stopRight is stop-list.
func (s State) Enforced() bool { return !s.Finished && s.Settings.StopRight == "stop-list" }

// Spent lists the counters that reached their budget.
func (s State) Spent() []Counter {
	var out []Counter
	if s.Counters.FixRounds >= s.Budgets.FixRounds {
		out = append(out, FixRounds)
	}
	if s.Counters.HookRelaunches >= s.Budgets.HookRelaunches {
		out = append(out, HookRelaunches)
	}
	return out
}

func (s State) counter(c Counter) (count, budget int, ok bool) {
	switch c {
	case FixRounds:
		return s.Counters.FixRounds, s.Budgets.FixRounds, true
	case HookRelaunches:
		return s.Counters.HookRelaunches, s.Budgets.HookRelaunches, true
	}
	return 0, 0, false
}

func (s *State) setCounter(c Counter, n int) {
	if c == FixRounds {
		s.Counters.FixRounds = n
	} else {
		s.Counters.HookRelaunches = n
	}
}

func defaults() State {
	return State{
		Version:  schemaVersion,
		Settings: Settings{RloqAnswer: "boss", StopRight: "stop-list", WorkBranch: "feature", PullRequest: true, Review: "full"},
		Delivery: Delivery{Branch: "", Merge: "none", Tidy: true},
		Budgets:  Budgets{FixRounds: 5, HookRelaunches: 3, Minutes: 15},
	}
}

func newState(preset Preset, batch string) State {
	s := defaults()
	s.Batch = batch
	s.Presets = []string{string(ATW)}
	if preset == PMF {
		s.Presets = []string{string(ATW), string(PMF)}
		s.Settings.WorkBranch, s.Settings.PullRequest, s.Settings.Review = "current", false, "light"
		s.Delivery.Tidy = false
	}
	return s
}

func encodeState(s State) []byte {
	b, _ := json.MarshalIndent(s, "", "  ")
	return append(b, '\n')
}

func decodeState(data []byte) (State, error) {
	var present map[string]json.RawMessage
	if err := json.Unmarshal(data, &present); err != nil {
		return State{}, decodeError(err)
	}
	for _, key := range []string{"version", "presets", "batch"} {
		if _, ok := present[key]; !ok {
			return State{}, &FieldError{key, "required"}
		}
	}
	s := defaults()
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return State{}, decodeError(err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return State{}, &FieldError{"json", "data after the top-level value"}
	}
	if err := validate(s); err != nil {
		return State{}, err
	}
	return s, nil
}

func decodeError(err error) error {
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) && typeErr.Field != "" {
		return &FieldError{typeErr.Field, "must be " + typeName(typeErr.Type.String())}
	}
	if msg := err.Error(); strings.HasPrefix(msg, "json: unknown field ") {
		return &FieldError{strings.Trim(strings.TrimPrefix(msg, "json: unknown field "), `"`), "unknown field"}
	}
	return &FieldError{"json", err.Error()}
}

func typeName(goType string) string {
	if strings.HasPrefix(goType, "int") || goType == "harness.StopMotive" {
		return "an integer"
	}
	return "a " + goType
}

func validate(s State) error {
	switch {
	case s.Version < 1:
		return &FieldError{"version", "must be 1"}
	case s.Version > schemaVersion:
		return &FieldError{"version", fmt.Sprintf("%d is newer than %d", s.Version, schemaVersion)}
	case len(s.Presets) == 0:
		return &FieldError{"presets", "must not be empty"}
	case strings.TrimSpace(s.Batch) == "":
		return &FieldError{"batch", "must not be empty"}
	}
	closed := []struct {
		field, value string
		allowed      []string
	}{
		{"settings.rloqAnswer", s.Settings.RloqAnswer, []string{"human", "boss"}},
		{"settings.stopRight", s.Settings.StopRight, []string{"free", "stop-list"}},
		{"settings.workBranch", s.Settings.WorkBranch, []string{"feature", "current"}},
		{"settings.review", s.Settings.Review, []string{"full", "light"}},
		{"delivery.merge", s.Delivery.Merge, []string{"none", "auto-to-develop"}},
	}
	for _, c := range closed {
		if !contains(c.allowed, c.value) {
			return &FieldError{c.field, "must be " + strings.Join(c.allowed, " or ")}
		}
	}
	numbers := []struct {
		field string
		value int
	}{
		{"budgets.fixRounds", s.Budgets.FixRounds}, {"budgets.hookRelaunches", s.Budgets.HookRelaunches},
		{"budgets.minutes", s.Budgets.Minutes}, {"counters.fixRounds", s.Counters.FixRounds},
		{"counters.hookRelaunches", s.Counters.HookRelaunches},
	}
	for _, n := range numbers {
		if n.value < 0 {
			return &FieldError{n.field, "must be an integer >= 0"}
		}
	}
	if s.Stop != nil {
		if !IsValid(s.Stop.Motive) {
			return &FieldError{"stop.motive", "must be an integer from 1 to 7"}
		}
		if strings.TrimSpace(s.Stop.Detail) == "" {
			return &FieldError{"stop.detail", "must not be empty"}
		}
	}
	return nil
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
