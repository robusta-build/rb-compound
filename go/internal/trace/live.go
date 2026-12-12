package trace

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/robusta-build/rb-compound/go/internal/audit"
)

const (
	liveDir      = "rbc-audit/live"
	maxPending   = 10 * time.Minute
	liveLifetime = 30 * 24 * time.Hour
	lockStale    = 10 * time.Second
)

// lockWait is how long a live file waits for its lock; a variable for the tests.
var lockWait = time.Second

type pendingCall struct {
	Origin       string    `json:"origin"` // Agent or SendMessage
	Launcher     string    `json:"launcher"`
	LauncherType string    `json:"launcherType"`
	ToolUseID    string    `json:"toolUseId"`
	Type         string    `json:"type,omitempty"`
	Target       string    `json:"target,omitempty"`
	At           time.Time `json:"at"`
}

type agentState struct {
	Type  string    `json:"type"`
	Start time.Time `json:"start"`
	Ended bool      `json:"ended"`
}

type bgShell struct {
	Owner    string `json:"owner"`
	Category string `json:"category"`
	SHA256   string `json:"sha256"`
	Left     bool   `json:"left"`
}

// liveFile is what the trace keeps between two hook processes of a session: no prompt, command text, input or response.
type liveFile struct {
	Pending    []pendingCall          `json:"pending"`
	Agents     map[string]*agentState `json:"agents"`
	Shells     map[string]time.Time   `json:"shells"`
	Background map[string]*bgShell    `json:"background"`
}

func (lf *liveFile) dropOldPending(now time.Time) {
	kept := lf.Pending[:0]
	for _, p := range lf.Pending {
		if now.Sub(p.At) <= maxPending {
			kept = append(kept, p)
		}
	}
	lf.Pending = kept
}

// takePending removes and returns the pending resume of agentID, else the oldest pending launch of agentType.
func (lf *liveFile) takePending(agentID, agentType string) (pendingCall, bool) {
	pick := -1
	for i, p := range lf.Pending {
		if p.Origin == "SendMessage" && p.Target == agentID && agentID != "" {
			pick = i
			break
		}
	}
	if pick < 0 {
		for i, p := range lf.Pending {
			if p.Origin == "Agent" && p.Type == agentType {
				pick = i
				break
			}
		}
	}
	if pick < 0 {
		return pendingCall{}, false
	}
	p := lf.Pending[pick]
	lf.Pending = append(lf.Pending[:pick], lf.Pending[pick+1:]...)
	return p, true
}

func (lf *liveFile) active() []audit.ActiveAgent { return sortedActive(lf.Agents) }

func safeSession(s string) bool {
	return s != "" && !strings.HasPrefix(s, ".") && !strings.ContainsAny(s, `/\:`) && !strings.Contains(s, "..")
}

// withLive runs change on the live file of the session under its lock and writes it back; change never runs when the lock is not obtained or the file cannot be used.
func (t tracer) withLive(session string, change func(*liveFile)) {
	if t.deps.DataDir == "" || !safeSession(session) {
		return
	}
	dir := filepath.Join(t.deps.DataDir, filepath.FromSlash(liveDir))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	path := filepath.Join(dir, session+".json")
	lock := path + ".lock"
	if !acquire(lock) {
		return
	}
	defer os.Remove(lock)
	lf, existed := readLive(path)
	if !existed {
		removeExpired(dir, t.now())
	}
	change(lf)
	_ = writeLive(path, lf)
}

func acquire(lock string) bool {
	deadline := time.Now().Add(lockWait)
	for {
		f, err := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			return f.Close() == nil
		}
		if !errors.Is(err, os.ErrExist) {
			return false
		}
		if info, statErr := os.Stat(lock); statErr == nil && time.Since(info.ModTime()) > lockStale {
			_ = os.Remove(lock)
			continue
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func readLive(path string) (*liveFile, bool) {
	lf := &liveFile{}
	data, err := os.ReadFile(path)
	existed := err == nil
	if err != nil || json.Unmarshal(data, lf) != nil {
		lf = &liveFile{}
	}
	if lf.Agents == nil {
		lf.Agents = map[string]*agentState{}
	}
	if lf.Shells == nil {
		lf.Shells = map[string]time.Time{}
	}
	if lf.Background == nil {
		lf.Background = map[string]*bgShell{}
	}
	return lf, existed
}

func writeLive(path string, lf *liveFile) error {
	data, err := json.Marshal(lf)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// removeExpired deletes the live files untouched for 30 days.
func removeExpired(dir string, now time.Time) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if info, err := e.Info(); err == nil && !e.IsDir() && strings.HasSuffix(e.Name(), ".json") && now.Sub(info.ModTime()) > liveLifetime {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}
