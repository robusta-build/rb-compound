// Package harness — the state of a run, its stories and the delivery tools of the Boss.
//
// Design: features/agent-iteration/drop-batches/drop-batches.design.md
// Requirements: R-DROPBATCHES-01, R-DROPBATCHES-04, R-DROPBATCHES-24, R-DROPBATCHES-25
//
// Design: features/agent-iteration-3/project-config/project-config.design.md
// Requirements: R-PROJECTCONFIG-41, R-PROJECTCONFIG-42, R-PROJECTCONFIG-43, R-PROJECTCONFIG-44
//
// Design: features/agent-iteration-3/run-trace/run-trace.design.md
// Requirements: R-RUNTRACE-61, R-RUNTRACE-62, R-RUNTRACE-64
package harness

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/config"
)

// StateFile is the name of the state file at the root of a worktree.
const StateFile = ".harness-state.json"

const schemaVersion = 4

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

// Minutes names the time budget in a refusal; Bump refuses it.
const Minutes Counter = "minutes"

type Stop struct {
	Motive StopMotive `json:"motive"`
	Detail string     `json:"detail"`
}

type Settings struct {
	RloqAnswer  string `json:"rloqAnswer"`
	StopRight   string `json:"stopRight"`
	PullRequest bool   `json:"pullRequest"`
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

// Counters holds the rounds per bug key (written by Attempt only) and the hook relaunches.
type Counters struct {
	FixRounds      map[string]int `json:"fixRounds"`
	HookRelaunches int            `json:"hookRelaunches"`
}

// Attempt is one accepted correction round of a bug; Changed is declared, never verified.
type Attempt struct {
	Bug     string `json:"bug"`
	Round   int    `json:"round"`
	Model   string `json:"model"`
	Changed string `json:"changed"`
	At      string `json:"at"`
}

// State is the content of the state file; the field order is the file order. Owner is the session_id of the session that launched the run, empty until a hook claims it.
type State struct {
	Version  int        `json:"version"`
	Presets  []string   `json:"presets"`
	Target   string     `json:"target"`
	Owner    string     `json:"owner"`
	Stories  []StoryRun `json:"stories"`
	Settings Settings   `json:"settings"`
	Delivery Delivery   `json:"delivery"`
	Budgets  Budgets    `json:"budgets"`
	Counters Counters   `json:"counters"`
	Attempts []Attempt  `json:"attempts"`
	Stop     *Stop      `json:"stop"`
	Finished bool       `json:"finished"`
	Run      *RunKey    `json:"run,omitempty"`
}

// RunKey identifies the `boss` run of a worktree: written by `rbc run start`, removed by `harness finish`.
type RunKey struct {
	ID     string `json:"id"`
	Target string `json:"target"`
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
	ErrRunOpen         = errors.New("run of another target is open")
)

// RunOpenError is the refusal of StartRun: the run key of another target is open in the worktree.
type RunOpenError struct{ ID, Target string }

func (e *RunOpenError) Error() string {
	return "run " + e.ID + " of " + e.Target + " is open in this worktree"
}

func (e *RunOpenError) Is(target error) bool { return target == ErrRunOpen }

// Enforced is true when the state binds the Boss: not finished and stopRight is stop-list.
func (s State) Enforced() bool { return !s.Finished && s.Settings.StopRight == "stop-list" }

// Spent lists the counters that reached their budget: hookRelaunches only.
func (s State) Spent() []Counter {
	var out []Counter
	if s.Counters.HookRelaunches >= s.Budgets.HookRelaunches {
		out = append(out, HookRelaunches)
	}
	return out
}

func (s State) counter(c Counter) (count, budget int, ok bool) {
	switch c {
	case HookRelaunches:
		return s.Counters.HookRelaunches, s.Budgets.HookRelaunches, true
	}
	return 0, 0, false
}

func (s *State) setCounter(n int) { s.Counters.HookRelaunches = n }

func defaults() State {
	return State{
		Version:  schemaVersion,
		Stories:  []StoryRun{},
		Counters: Counters{FixRounds: map[string]int{}},
		Attempts: []Attempt{},
		Settings: Settings{RloqAnswer: "boss", StopRight: "stop-list", PullRequest: true},
		Delivery: Delivery{Branch: "", Merge: "none", Tidy: true},
		Budgets:  Budgets{FixRounds: 5, HookRelaunches: 3, Minutes: 15},
	}
}

func newState(preset Preset, target string) State {
	return newConfiguredState(config.Config{}, preset, target)
}

func newConfiguredState(c config.Config, preset Preset, target string) State {
	s := defaults()
	s.Target = target
	applyPreset(&s, c, preset)
	return s
}

// applyPreset sets presets, then settings, delivery.merge, delivery.tidy and budgets: default, rbc.yaml, preset.
func applyPreset(s *State, c config.Config, preset Preset) {
	s.Presets = []string{string(ATW)}
	applyConfig(s, c)
	if preset == PMF {
		s.Presets = []string{string(ATW), string(PMF)}
		s.Settings.PullRequest = false
		s.Delivery.Tidy = false
	}
}

// presetOf is PMF when presets holds pmf, ATW otherwise.
func presetOf(s State) Preset {
	if contains(s.Presets, string(PMF)) {
		return PMF
	}
	return ATW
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
	if runOnly(present) {
		return State{}, ErrAbsent
	}
	if _, ok := present["batch"]; ok {
		return State{}, &FieldError{"batch", "unknown field"}
	}
	for _, key := range []string{"version", "presets", "target"} {
		if _, ok := present[key]; !ok {
			return State{}, &FieldError{key, "required"}
		}
	}
	data = dropVersionOneFixRounds(present, data)
	data = dropLegacySettings(present, data)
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
	if s.Counters.FixRounds == nil {
		s.Counters.FixRounds = map[string]int{}
	}
	if s.Attempts == nil {
		s.Attempts = []Attempt{}
	}
	if s.Stories == nil {
		s.Stories = []StoryRun{}
	}
	for i := range s.Stories {
		if s.Stories[i].DependsOn == nil {
			s.Stories[i].DependsOn = []string{}
		}
	}
	s.Version = schemaVersion
	return s, nil
}

// runOnly is true for a file whose only key is `run`: it reads as no state.
func runOnly(present map[string]json.RawMessage) bool {
	_, ok := present["run"]
	return ok && len(present) == 1
}

// dropLegacySettings removes the `review` and `workBranch` keys of `settings`, whatever their value: those settings no longer exist.
func dropLegacySettings(present map[string]json.RawMessage, data []byte) []byte {
	var settings map[string]json.RawMessage
	if json.Unmarshal(present["settings"], &settings) != nil {
		return data
	}
	_, review := settings["review"]
	_, workBranch := settings["workBranch"]
	if !review && !workBranch {
		return data
	}
	delete(settings, "review")
	delete(settings, "workBranch")
	present["settings"], _ = json.Marshal(settings)
	out, err := json.Marshal(present)
	if err != nil {
		return data
	}
	return out
}

// dropVersionOneFixRounds removes the integer `counters.fixRounds` of a version 1 file.
func dropVersionOneFixRounds(present map[string]json.RawMessage, data []byte) []byte {
	var version int
	if json.Unmarshal(present["version"], &version) != nil || version != 1 {
		return data
	}
	var counters map[string]json.RawMessage
	if json.Unmarshal(present["counters"], &counters) != nil {
		return data
	}
	delete(counters, "fixRounds")
	present["counters"], _ = json.Marshal(counters)
	out, err := json.Marshal(present)
	if err != nil {
		return data
	}
	return out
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
	if strings.HasPrefix(goType, "map[") {
		return "an object"
	}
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
	case strings.TrimSpace(s.Target) == "":
		return &FieldError{"target", "must not be empty"}
	}
	if err := validateStories(s); err != nil {
		return err
	}
	closed := []struct {
		field, value string
		allowed      []string
	}{
		{"settings.rloqAnswer", s.Settings.RloqAnswer, config.RloqAnswers},
		{"settings.stopRight", s.Settings.StopRight, config.StopRights},
		{"delivery.merge", s.Delivery.Merge, config.Merges},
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
		{"budgets.minutes", s.Budgets.Minutes},
		{"counters.hookRelaunches", s.Counters.HookRelaunches},
	}
	for _, n := range numbers {
		if n.value < 0 {
			return &FieldError{n.field, "must be an integer >= 0"}
		}
	}
	if err := validateAttempts(s); err != nil {
		return err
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

func validateAttempts(s State) error {
	keys := make([]string, 0, len(s.Counters.FixRounds))
	for k := range s.Counters.FixRounds {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if s.Counters.FixRounds[k] < 0 {
			return &FieldError{"counters.fixRounds." + k, "must be an integer >= 0"}
		}
	}
	for i, a := range s.Attempts {
		field := func(name string) string { return fmt.Sprintf("attempts[%d].%s", i, name) }
		if _, err := time.Parse(time.RFC3339, a.At); err != nil {
			return &FieldError{field("at"), "must be an RFC 3339 time"}
		}
		switch {
		case strings.TrimSpace(a.Bug) == "":
			return &FieldError{field("bug"), "must not be empty"}
		case strings.TrimSpace(a.Model) == "":
			return &FieldError{field("model"), "must not be empty"}
		case a.Round < 1:
			return &FieldError{field("round"), "must be an integer >= 1"}
		}
	}
	return nil
}

func validateStories(s State) error {
	for i, r := range s.Stories {
		field := func(name string) string { return fmt.Sprintf("stories[%d].%s", i, name) }
		switch r.Status {
		case StoryRunning, StorySubmitted, StoryStopped, StorySkipped:
		default:
			return &FieldError{field("status"), "must be running, submitted, stopped or skipped"}
		}
		switch {
		case strings.TrimSpace(r.Story) == "":
			return &FieldError{field("story"), "must not be empty"}
		case (r.Status == StoryStopped) != (r.Stop != nil):
			return &FieldError{field("stop"), "set when stopped, and only then"}
		case (r.Status == StorySkipped) != (r.Cause != ""):
			return &FieldError{field("cause"), "set when skipped, and only then"}
		case r.Stop != nil && (!IsValid(r.Stop.Motive) || strings.TrimSpace(r.Stop.Detail) == ""):
			return &FieldError{field("stop"), "needs a motive from 1 to 7 and a detail"}
		}
	}
	return nil
}
