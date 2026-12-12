package harness

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// ReportsDir is the folder of the run reports, at the root of a worktree.
const ReportsDir = ".harness-reports"

const (
	reportExcludeLine = "/" + ReportsDir + "/"
	reportVersion     = 1
	runsDir           = ".runs"
)

var (
	ErrNoReport       = errors.New("no report")
	ErrInvalidAgentID = errors.New("invalid agent id")
)

type Status string

var statuses = []Status{"DONE", "DONE_WITH_CONCERNS", "NEEDS_CONTEXT", "BLOCKED"}

type Measured struct {
	Start   string `json:"start,omitempty"`
	End     string `json:"end"`
	Seconds *int   `json:"seconds,omitempty"`
	Run     string `json:"run"` // "" without a run key
}

// ReportRuling is one decision of the run, same fields as the epic's ruling.
type ReportRuling struct {
	Decided     string `json:"decided"`
	Why         string `json:"why"`
	CostIfWrong Cost   `json:"costIfWrong"`
	Origin      string `json:"origin"`
}

type ReportTests struct {
	Passed int `json:"passed"`
	Failed int `json:"failed"`
}

// RunReport is the report file; Measured, Missing and Fault are written by the harness only.
type RunReport struct {
	Version  int            `json:"version"`
	Agent    string         `json:"agent"`
	Story    string         `json:"story"`
	Status   Status         `json:"status"`
	Files    []string       `json:"files"`
	Commands []string       `json:"commands"`
	Tests    ReportTests    `json:"tests"`
	Ruled    []ReportRuling `json:"ruled"`
	Measured *Measured      `json:"measured,omitempty"`
	Missing  bool           `json:"missing,omitempty"`
	Fault    string         `json:"fault,omitempty"`
}

type reportStub struct {
	Version  int       `json:"version"`
	Agent    string    `json:"agent"`
	Missing  bool      `json:"missing"`
	Fault    string    `json:"fault"`
	Measured *Measured `json:"measured"`
}

// ReportStore reads and writes the run reports of one worktree, one current run per agent id.
type ReportStore interface {
	// Path is the absolute path of the current report; ErrInvalidAgentID for an unsafe id.
	Path(agentID string) (string, error)
	// Begin records the start of a run and its run id: kept for a run not ended, a new run after an ended one; Complete and Missing write the id as measured.run.
	Begin(agentID string, now time.Time, run string) (path string, err error)
	// Check reads the current report: nil, ErrNoReport, a *FieldError naming the fault, or an I/O error.
	Check(agentID string) error
	// Refuse counts one refusal of the current run; ErrBudgetExhausted when budget is reached, count unchanged.
	Refuse(agentID string, budget int) (left int, err error)
	// Complete writes the measured part into the valid report and ends the run.
	Complete(agentID string, now time.Time) error
	// Missing replaces the report with the harness stub and ends the run.
	Missing(agentID, agentType string, now time.Time, fault string) error
	// Ended is true once Complete or Missing ended the current run.
	Ended(agentID string) (bool, error)
}

type runRecord struct {
	Start    string `json:"start,omitempty"`
	Run      string `json:"run,omitempty"`
	Refusals int    `json:"refusals"`
	Ended    bool   `json:"ended"`
}

type reportStore struct{ root string }

// OpenReports resolves the worktree root of dir with git; ErrNotRepository outside a repository.
func OpenReports(dir string) (ReportStore, error) {
	out, err := runGit(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrNotRepository, dir)
	}
	return &reportStore{root: filepath.FromSlash(out)}, nil
}

func (r *reportStore) dir() string { return filepath.Join(r.root, ReportsDir) }

func (r *reportStore) Path(agentID string) (string, error) {
	if err := checkAgentID(agentID); err != nil {
		return "", err
	}
	return filepath.Join(r.dir(), agentID+".json"), nil
}

func checkAgentID(id string) error {
	if id == "" || strings.HasPrefix(id, ".") || strings.ContainsAny(id, `/\`) || strings.Contains(id, "..") {
		return fmt.Errorf("%w: %q", ErrInvalidAgentID, id)
	}
	return nil
}

func (r *reportStore) recordPath(agentID string) string {
	return filepath.Join(r.dir(), runsDir, agentID+".json")
}

func (r *reportStore) ensureDir() error {
	if _, err := os.Stat(r.dir()); err == nil {
		return os.MkdirAll(filepath.Join(r.dir(), runsDir), 0o755)
	}
	if err := os.MkdirAll(filepath.Join(r.dir(), runsDir), 0o755); err != nil {
		return err
	}
	return excludeFromGit(r.root, reportExcludeLine)
}

func (r *reportStore) readRecord(agentID string) (rec runRecord, found bool, err error) {
	data, err := os.ReadFile(r.recordPath(agentID))
	if errors.Is(err, os.ErrNotExist) {
		return rec, false, nil
	}
	if err != nil {
		return rec, false, err
	}
	if err := json.Unmarshal(data, &rec); err != nil {
		return runRecord{}, false, fmt.Errorf("run record of %s: %w", agentID, err)
	}
	return rec, true, nil
}

func (r *reportStore) writeRecord(agentID string, rec runRecord) error {
	data, _ := json.MarshalIndent(rec, "", "  ")
	return writeAtomic(r.recordPath(agentID), append(data, '\n'))
}

func (r *reportStore) Begin(agentID string, now time.Time, run string) (string, error) {
	path, err := r.Path(agentID)
	if err != nil {
		return "", err
	}
	if err := r.ensureDir(); err != nil {
		return "", err
	}
	rec, found, err := r.readRecord(agentID)
	if err != nil {
		return "", err
	}
	if found && !rec.Ended {
		return path, nil
	}
	if found {
		if err := r.archive(agentID, path); err != nil {
			return "", err
		}
	}
	return path, r.writeRecord(agentID, runRecord{Start: stamp(now), Run: run})
}

func (r *reportStore) archive(agentID, path string) error {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	for n := 1; ; n++ {
		target := filepath.Join(r.dir(), agentID+"."+strconv.Itoa(n)+".json")
		if _, err := os.Stat(target); errors.Is(err, os.ErrNotExist) {
			return os.Rename(path, target)
		}
	}
}

func stamp(t time.Time) string { return t.UTC().Truncate(time.Second).Format(time.RFC3339) }

func (r *reportStore) Check(agentID string) error {
	path, err := r.Path(agentID)
	if err != nil {
		return err
	}
	_, err = readReportFile(path)
	return err
}

func readReportFile(path string) (RunReport, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return RunReport{}, ErrNoReport
	}
	if err != nil {
		return RunReport{}, err
	}
	return decodeReport(data)
}

func decodeReport(data []byte) (RunReport, error) {
	var present map[string]json.RawMessage
	if err := json.Unmarshal(data, &present); err != nil {
		return RunReport{}, decodeError(err)
	}
	for _, key := range []string{"version", "agent", "story", "status", "files", "commands", "tests", "ruled"} {
		if raw, ok := present[key]; !ok || string(bytes.TrimSpace(raw)) == "null" {
			return RunReport{}, &FieldError{key, "required"}
		}
	}
	var rep RunReport
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&rep); err != nil {
		return RunReport{}, decodeError(err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return RunReport{}, &FieldError{"json", "data after the top-level value"}
	}
	return rep, validateReport(rep)
}

func validateReport(rep RunReport) error {
	switch {
	case rep.Version != reportVersion:
		return &FieldError{"version", "must be 1"}
	case strings.TrimSpace(rep.Agent) == "":
		return &FieldError{"agent", "must not be blank"}
	case strings.TrimSpace(rep.Story) == "":
		return &FieldError{"story", "must not be blank"}
	case !validStatus(rep.Status):
		return &FieldError{"status", "must be DONE, DONE_WITH_CONCERNS, NEEDS_CONTEXT or BLOCKED"}
	}
	for i, ruling := range rep.Ruled {
		field := fmt.Sprintf("ruled[%d].", i)
		if strings.TrimSpace(ruling.Decided) == "" {
			return &FieldError{field + "decided", "must not be blank"}
		}
		switch ruling.CostIfWrong {
		case ReversibleInStory, ReversibleInEpic, TouchesOutside:
		default:
			return &FieldError{field + "costIfWrong", "must be reversible-in-story, reversible-in-epic or touches-outside"}
		}
	}
	return nil
}

func validStatus(s Status) bool {
	for _, ok := range statuses {
		if s == ok {
			return true
		}
	}
	return false
}

func (r *reportStore) Refuse(agentID string, budget int) (int, error) {
	if err := checkAgentID(agentID); err != nil {
		return 0, err
	}
	if err := r.ensureDir(); err != nil {
		return 0, err
	}
	rec, _, err := r.readRecord(agentID)
	if err != nil {
		return 0, err
	}
	if rec.Refusals >= budget {
		return 0, fmt.Errorf("%w: refusals %d/%d", ErrBudgetExhausted, rec.Refusals, budget)
	}
	rec.Refusals++
	return budget - rec.Refusals, r.writeRecord(agentID, rec)
}

func (r *reportStore) measured(agentID string, now time.Time) (*Measured, runRecord, error) {
	rec, _, err := r.readRecord(agentID)
	if err != nil {
		return nil, rec, err
	}
	m := &Measured{Start: rec.Start, End: stamp(now), Run: rec.Run}
	if start, perr := time.Parse(time.RFC3339, rec.Start); perr == nil {
		seconds := max(0, int(now.Sub(start).Seconds()))
		m.Seconds = &seconds
	} else {
		m.Start = ""
	}
	return m, rec, nil
}

func (r *reportStore) Complete(agentID string, now time.Time) error {
	path, err := r.Path(agentID)
	if err != nil {
		return err
	}
	rep, err := readReportFile(path)
	if err != nil {
		return err
	}
	m, rec, err := r.measured(agentID, now)
	if err != nil {
		return err
	}
	rep.Measured, rep.Missing, rep.Fault = m, false, ""
	return r.finish(agentID, path, rep, rec)
}

func (r *reportStore) Missing(agentID, agentType string, now time.Time, fault string) error {
	path, err := r.Path(agentID)
	if err != nil {
		return err
	}
	m, rec, err := r.measured(agentID, now)
	if err != nil {
		return err
	}
	return r.finish(agentID, path, reportStub{Version: reportVersion, Agent: agentType, Missing: true, Fault: fault, Measured: m}, rec)
}

func (r *reportStore) finish(agentID, path string, content any, rec runRecord) error {
	if err := r.ensureDir(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(content, "", "  ")
	if err != nil {
		return err
	}
	if err := writeAtomic(path, append(data, '\n')); err != nil {
		return err
	}
	rec.Ended = true
	return r.writeRecord(agentID, rec)
}

func (r *reportStore) Ended(agentID string) (bool, error) {
	if err := checkAgentID(agentID); err != nil {
		return false, err
	}
	rec, _, err := r.readRecord(agentID)
	return rec.Ended, err
}

// writeAtomic writes through a temporary file, fsync and rename; the rename retries on Windows.
func writeAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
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
	if err == nil {
		err = renameRetry(tmp, path)
	}
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	syncDir(filepath.Dir(path))
	return nil
}

func renameRetry(from, to string) error {
	attempts := 1
	if runtime.GOOS == "windows" {
		attempts = 20
	}
	var err error
	for i := 0; i < attempts; i++ {
		if err = os.Rename(from, to); err == nil {
			return nil
		}
		time.Sleep(25 * time.Millisecond)
	}
	return err
}
