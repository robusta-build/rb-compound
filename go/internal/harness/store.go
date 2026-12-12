package harness

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/config"
)

const excludeLine = "/" + StateFile + "*"

type LaunchOutcome string

const (
	Fresh    LaunchOutcome = "fresh"
	Resumed  LaunchOutcome = "resumed"
	Reset    LaunchOutcome = "reset"
	Replaced LaunchOutcome = "replaced"
)

// LaunchRequest is one `harness write`: Target is the slug of the story or epic the run works on.
type LaunchRequest struct {
	Preset Preset
	Target string
	Reset  bool
}

// Launch is the result of a launch; Switched, Rollback and Dirty are empty or false in the plain cases.
type Launch struct {
	Outcome   LaunchOutcome
	OldTarget string // set for Replaced
	Switched  Preset // the preset the file held before a switching resume
	Rollback  string // the tag of a state that ends in PMF, set or kept
	Dirty     bool   // this call set the tag with uncommitted tracked changes
}

// RunStart is the result of StartRun.
type RunStart struct {
	ID      string
	Resumed bool
}

// StateStore reads and writes the state file of one worktree.
type StateStore interface {
	// Read returns the state with defaults filled; ErrAbsent, or a *FieldError for an invalid file.
	Read() (State, error)
	// Launch resolves the target, then creates, resumes, resets or replaces the state, syncs its stories,
	// sets the rollback tag of a PMF state and adds the git exclusion. A *FieldError (preset, target)
	// or a *LaunchRefusal leaves the state file, the tags and info/exclude unchanged.
	Launch(req LaunchRequest) (Launch, error)
	// Sync re-reads the stories of the target from features/ under the lock, writes and returns the state;
	// ErrAbsent without a state file.
	Sync() (State, error)
	// StopStory stops a story of the run on motive 4 or 7 and skips its transitive dependants;
	// a *FieldError (stop.story, stop.motive, stop.detail) leaves the file unchanged.
	StopStory(story string, stop Stop) error
	// Deliver sets delivery.branch; a *FieldError for an empty name, develop or main.
	Deliver(branch string) error
	// Stop records a stop; a *FieldError for motive or detail leaves the file unchanged.
	Stop(stop Stop) error
	// Finish sets the end marker.
	Finish() error
	// Bump counts one more use of a counter and returns the remaining count; ErrBudgetExhausted leaves it unchanged.
	Bump(counter Counter) (remaining int, err error)
	// Attempt counts one correction round of bug and returns the rounds left for it;
	// a *Refusal, a *FieldError or ErrAbsent leaves the file unchanged.
	Attempt(bug, model, changed string) (remaining int, err error)
	// StartRun resumes the run key of the same target, else writes a new key (a run-only file when no state file exists);
	// the key of another target is ErrRunOpen (a *RunOpenError) and nothing is written, unless reset. Adds the git exclusion; ErrLocked.
	StartRun(target string, now time.Time, reset bool) (RunStart, error)
	// Run is the id of the run key; nil without it or when the file is unreadable, never fails.
	Run() *string
	// Update is the locked read-modify-write the other methods use.
	Update(change func(*State) error) error
}

type store struct {
	root         string
	lockWait     time.Duration
	lockStale    time.Duration
	beforeRename func() error
	now          func() time.Time
}

// Open resolves the worktree root of dir with git; ErrNotRepository outside a repository.
func Open(dir string) (StateStore, error) {
	out, err := runGit(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrNotRepository, dir)
	}
	return &store{root: filepath.FromSlash(out), lockWait: 2 * time.Second, lockStale: 10 * time.Second, now: time.Now}, nil
}

func runGit(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	return strings.TrimRight(string(out), "\r\n"), err
}

func (s *store) path() string { return filepath.Join(s.root, StateFile) }

func (s *store) Read() (State, error) {
	data, err := os.ReadFile(s.path())
	if errors.Is(err, os.ErrNotExist) {
		return State{}, ErrAbsent
	}
	if err != nil {
		return State{}, err
	}
	return decodeState(data)
}

func (s *store) Update(change func(*State) error) error {
	return s.locked(func() error {
		st, err := s.Read()
		if err != nil {
			return err
		}
		return s.apply(st, change)
	})
}

func (s *store) apply(st State, change func(*State) error) error {
	if err := change(&st); err != nil {
		return err
	}
	if err := validate(st); err != nil {
		return err
	}
	return s.write(st)
}

// Launch writes the state of a run and, for PMF, sets or keeps its rollback tag.
func (s *store) Launch(req LaunchRequest) (Launch, error) {
	if err := checkLaunchRequest(s.root, req); err != nil {
		return Launch{}, err
	}
	cfg, err := config.Load(s.root)
	if err != nil {
		return Launch{}, err
	}
	var result Launch
	var spent error
	err = s.locked(func() error {
		old, readErr := s.Read()
		if readErr != nil && !errors.Is(readErr, ErrAbsent) && !req.Reset {
			return readErr
		}
		absent := readErr != nil
		runKey := s.runKey()
		next, outcome := s.nextState(cfg, req, old, absent)
		next.Run = runKey
		syncStories(s.root, &next)
		result = Launch{Outcome: outcome.Outcome, OldTarget: outcome.OldTarget}
		if outcome.Outcome == Resumed {
			if presetOf(old) != req.Preset {
				result.Switched = presetOf(old)
			}
			if list := spentList(next); list != "" {
				spent = fmt.Errorf("%w: %s; relaunch with --reset", ErrBudgetExhausted, list)
				next.Stop = &Stop{Motive: EscalationBudgetExhausted, Detail: spent.Error()}
			}
		}
		created, err := s.prepareTag(req, old, absent, outcome.Outcome, spent == nil, &result)
		if err != nil {
			return err
		}
		if err := s.writeLaunched(next); err != nil {
			if created != "" {
				deleteTag(s.root, created)
			}
			return err
		}
		return nil
	})
	if err != nil {
		return Launch{}, err
	}
	return result, spent
}

func (s *store) nextState(cfg config.Config, req LaunchRequest, old State, absent bool) (State, Launch) {
	switch {
	case req.Reset:
		return newConfiguredState(cfg, req.Preset, req.Target), Launch{Outcome: Reset}
	case absent:
		return newConfiguredState(cfg, req.Preset, req.Target), Launch{Outcome: Fresh}
	case old.Target != req.Target:
		return newConfiguredState(cfg, req.Preset, req.Target), Launch{Outcome: Replaced, OldTarget: old.Target}
	}
	old.Stop, old.Finished, old.Owner = nil, false, ""
	old.Delivery.Branch = ""
	applyPreset(&old, cfg, req.Preset)
	return old, Launch{Outcome: Resumed}
}

// prepareTag decides the rollback tag of a state that ends in PMF and sets it when absent; it returns the tag this call created.
func (s *store) prepareTag(req LaunchRequest, old State, absent bool, outcome LaunchOutcome, noSpentBudget bool, result *Launch) (string, error) {
	if req.Preset != PMF {
		return "", nil
	}
	tag := RollbackTag(req.Target)
	if tagExists(s.root, tag) {
		kept := outcome == Resumed || (!absent && presetOf(old) == PMF)
		if !kept {
			return "", &LaunchRefusal{Reason: TagExists, Tag: tag}
		}
		result.Rollback = tag
		return "", nil
	}
	if !noSpentBudget {
		return "", nil
	}
	dirty := trackedChanges(s.root)
	if err := setTag(s.root, tag); err != nil {
		return "", err
	}
	result.Rollback, result.Dirty = tag, dirty
	return tag, nil
}

func (s *store) writeLaunched(next State) error {
	if err := excludeFromGit(s.root, excludeLine); err != nil {
		return err
	}
	return s.write(next)
}

func spentList(st State) string {
	var parts []string
	for _, c := range st.Spent() {
		n, b, _ := st.counter(c)
		parts = append(parts, fmt.Sprintf("%s %d/%d", c, n, b))
	}
	return strings.Join(parts, ", ")
}

func (s *store) Deliver(branch string) error {
	if err := CheckDeliveryBranch(branch); err != nil {
		return err
	}
	return s.Update(func(st *State) error { st.Delivery.Branch = branch; return nil })
}

// CheckDeliveryBranch is the rule of delivery.branch: a feature branch, never empty, develop or main.
func CheckDeliveryBranch(branch string) error {
	if b := strings.TrimSpace(branch); b == "" || b == "develop" || b == "main" {
		return &FieldError{"delivery.branch", "must be a feature branch, not empty, develop or main"}
	}
	return nil
}

func (s *store) Stop(stop Stop) error {
	return s.Update(func(st *State) error { st.Stop = &stop; return nil })
}

func (s *store) Sync() (State, error) {
	var out State
	err := s.Update(func(st *State) error {
		syncStories(s.root, st)
		out = *st
		return nil
	})
	return out, err
}

func (s *store) StopStory(story string, stop Stop) error {
	return s.Update(func(st *State) error { return stopStory(s.root, st, story, stop) })
}

func (s *store) Finish() error {
	return s.locked(func() error {
		data, err := os.ReadFile(s.path())
		if err == nil && isRunOnly(data) {
			return os.Remove(s.path())
		}
		st, err := s.Read()
		if err != nil {
			return err
		}
		return s.apply(st, func(st *State) error { st.Finished, st.Run = true, nil; return nil })
	})
}

func isRunOnly(data []byte) bool {
	var present map[string]json.RawMessage
	return json.Unmarshal(data, &present) == nil && runOnly(present)
}

// runKey reads the run key of the file, nil when absent or unreadable.
func (s *store) runKey() *RunKey {
	data, err := os.ReadFile(s.path())
	if err != nil {
		return nil
	}
	var file struct {
		Run *RunKey `json:"run"`
	}
	if json.Unmarshal(data, &file) != nil {
		return nil
	}
	return file.Run
}

func (s *store) Run() *string {
	if key := s.runKey(); key != nil && key.ID != "" {
		return &key.ID
	}
	return nil
}

func (s *store) StartRun(target string, now time.Time, reset bool) (RunStart, error) {
	var out RunStart
	err := s.locked(func() error {
		if key := s.runKey(); key != nil && !reset {
			if key.Target != target {
				return &RunOpenError{ID: key.ID, Target: key.Target}
			}
			out = RunStart{ID: key.ID, Resumed: true}
			return nil
		}
		key := &RunKey{ID: newRunID(now), Target: target}
		out = RunStart{ID: key.ID}
		if err := excludeFromGit(s.root, excludeLine); err != nil {
			return err
		}
		return s.writeRun(key)
	})
	return out, err
}

// writeRun sets the run key on the existing state, or writes a run-only file when none exists.
func (s *store) writeRun(key *RunKey) error {
	st, err := s.Read()
	if errors.Is(err, ErrAbsent) {
		data, _ := json.MarshalIndent(struct {
			Run *RunKey `json:"run"`
		}{key}, "", "  ")
		return s.writeRaw(append(data, '\n'))
	}
	if err != nil {
		return err
	}
	st.Run = key
	return s.write(st)
}

func newRunID(now time.Time) string {
	var b [2]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("%s-%x", now.UTC().Format("20060102T150405Z"), b)
}

func (s *store) Bump(counter Counter) (int, error) {
	remaining := 0
	err := s.Update(func(st *State) error {
		n, budget, ok := st.counter(counter)
		if !ok {
			return &FieldError{"counter", fmt.Sprintf("unknown counter %q", counter)}
		}
		if n >= budget {
			return fmt.Errorf("%w: %s %d/%d", ErrBudgetExhausted, counter, n, budget)
		}
		st.setCounter(n + 1)
		remaining = budget - n - 1
		return nil
	})
	return remaining, err
}

func (s *store) locked(fn func() error) error {
	lock := s.path() + ".lock"
	if err := s.acquire(lock); err != nil {
		return err
	}
	defer os.Remove(lock)
	return fn()
}

func (s *store) acquire(lock string) error {
	deadline := time.Now().Add(s.lockWait)
	for {
		f, err := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			fmt.Fprintf(f, "%d %s\n", os.Getpid(), time.Now().UTC().Format(time.RFC3339))
			return f.Close()
		}
		if !errors.Is(err, os.ErrExist) {
			return err
		}
		if info, statErr := os.Stat(lock); statErr == nil && time.Since(info.ModTime()) > s.lockStale {
			_ = os.Remove(lock)
			continue
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%w: %s", ErrLocked, lock)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (s *store) write(st State) error { return s.writeRaw(encodeState(st)) }

func (s *store) writeRaw(data []byte) error {
	tmp := s.path() + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err == nil && s.beforeRename != nil {
		err = s.beforeRename()
	}
	if err == nil {
		err = s.rename(tmp)
	}
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	syncDir(s.root)
	return nil
}

// rename retries on Windows, where a reader holding the target open makes it fail.
func (s *store) rename(tmp string) error {
	attempts := 1
	if runtime.GOOS == "windows" {
		attempts = 20
	}
	var err error
	for i := 0; i < attempts; i++ {
		if err = os.Rename(tmp, s.path()); err == nil {
			return nil
		}
		time.Sleep(25 * time.Millisecond)
	}
	return err
}

func syncDir(dir string) {
	if runtime.GOOS == "windows" {
		return
	}
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
}

// excludeFromGit adds line once to info/exclude of the common git directory of the worktree at root.
func excludeFromGit(root, line string) error {
	out, err := runGit(root, "rev-parse", "--git-path", "info/exclude")
	if err != nil {
		return fmt.Errorf("exclude file: %w", err)
	}
	path := filepath.FromSlash(out)
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	existing, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for _, l := range strings.Split(string(existing), "\n") {
		if strings.TrimSpace(l) == line {
			return nil
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	text := line + "\n"
	if len(existing) > 0 && !strings.HasSuffix(string(existing), "\n") {
		text = "\n" + text
	}
	_, err = f.WriteString(text)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}
