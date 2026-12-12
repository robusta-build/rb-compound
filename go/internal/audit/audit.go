// Package audit — the journal of the actions and interruptions of a session: one JSON line per event, appended to a month file.
//
// Design: features/agent-iteration-3/audit-journal/audit-journal.design.md
// Requirements: R-AUDITJOURNAL-21, R-AUDITJOURNAL-22, R-AUDITJOURNAL-23, R-AUDITJOURNAL-25, R-AUDITJOURNAL-44
//
// Design: features/agent-iteration-3/run-trace/run-trace.design.md
// Requirements: R-RUNTRACE-45, R-RUNTRACE-63
package audit

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// Kind is the closed list of the line kinds.
type Kind string

const (
	KindCall       Kind = "call"
	KindMessage    Kind = "message"
	KindWrite      Kind = "write"
	KindRelaunch   Kind = "relaunch"
	KindGit        Kind = "git"
	KindBulker     Kind = "bulker"
	KindStop       Kind = "stop"
	KindQuestion   Kind = "question"
	KindPermission Kind = "permission"
	KindAgent      Kind = "agent"
	KindDecision   Kind = "decision"
	KindRunning    Kind = "running"
	KindShell      Kind = "shell"
	KindTest       Kind = "test"
)

// RelaunchWords are the prompts that relaunch a run, the only list in Go.
var RelaunchWords = []string{"lgtm", "lfg", "commit", "ok"}

// ErrTooLong is a line of 4096 bytes or more, newline included.
var ErrTooLong = errors.New("audit line too long")

const (
	folder  = "rbc-audit"
	maxLine = 4096
)

// ActiveAgent is one agent started and not ended, in a `running` line.
type ActiveAgent struct {
	AgentID string `json:"agentId"`
	Agent   string `json:"agent"`
}

// Task is one background task of a `running` line: the four kept fields.
type Task struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Status    string `json:"status"`
	AgentType string `json:"agentType"`
}

// Line is one journal entry; a nil pointer of the twelve first fields is written null, v is set by the journal.
// The fields from Parent on are written only when set; Parent is the one string whose empty value is written.
type Line struct {
	Kind     Kind
	At       time.Time
	Project  string
	Session  string
	Agent    *string
	Verb     *string
	Target   *string
	Feature  *string
	Launcher string
	Run      *string
	AgentID  *string

	Parent    *string
	Origin    string
	Event     string
	Guard     string
	Reason    string
	Blocked   *bool
	Status    string
	Category  string
	SHA256    string
	Seconds   *int
	Exit      *int
	ToolUseID string
	TaskID    string
	Active    any // []ActiveAgent in a `running` line, the count of agents in a `test` line; nil: absent
	Tasks     []Task
	WithTasks bool // writes `tasks` even when empty
	Load      *float64
}

type wire struct {
	V        string  `json:"v"`
	At       string  `json:"at"`
	Project  string  `json:"project"`
	Session  string  `json:"session"`
	Kind     Kind    `json:"kind"`
	Agent    *string `json:"agent"`
	Verb     *string `json:"verb"`
	Target   *string `json:"target"`
	Feature  *string `json:"feature"`
	Launcher string  `json:"launcher"`
	Run      *string `json:"run"`
	AgentID  *string `json:"agentId"`

	Parent    *string  `json:"parent,omitempty"`
	Origin    string   `json:"origin,omitempty"`
	Event     string   `json:"event,omitempty"`
	Guard     string   `json:"guard,omitempty"`
	Reason    string   `json:"reason,omitempty"`
	Blocked   *bool    `json:"blocked,omitempty"`
	Status    string   `json:"status,omitempty"`
	Category  string   `json:"category,omitempty"`
	SHA256    string   `json:"sha256,omitempty"`
	Seconds   *int     `json:"seconds,omitempty"`
	Exit      *int     `json:"exit,omitempty"`
	ToolUseID string   `json:"toolUseId,omitempty"`
	TaskID    string   `json:"taskId,omitempty"`
	Active    any      `json:"active,omitempty"`
	Tasks     *[]Task  `json:"tasks,omitempty"`
	Load      *float64 `json:"load,omitempty"`
}

// Journal appends lines under <dataDir>/rbc-audit.
type Journal struct{ dir, version string }

// Open is the journal of a data folder; it does no I/O before the first Append.
func Open(dataDir, version string) Journal {
	return Journal{dir: filepath.Join(dataDir, folder), version: version}
}

// Append writes one newline-terminated JSON object in one append write, creating the folder and the month file; nothing is written on an error.
func (j Journal) Append(l Line) error {
	w := wire{j.version, l.At.Format("2006-01-02T15:04:05.000-07:00"), l.Project, l.Session, l.Kind,
		l.Agent, l.Verb, l.Target, l.Feature, l.Launcher, l.Run, l.AgentID,
		l.Parent, l.Origin, l.Event, l.Guard, l.Reason, l.Blocked, l.Status, l.Category, l.SHA256, l.Seconds, l.Exit, l.ToolUseID, l.TaskID, l.Active, nil, l.Load}
	if l.WithTasks || len(l.Tasks) > 0 {
		tasks := append([]Task{}, l.Tasks...)
		w.Tasks = &tasks
	}
	data, err := json.Marshal(w)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if len(data) >= maxLine {
		return ErrTooLong
	}
	if err := os.MkdirAll(j.dir, 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(j.dir, l.At.Format("2006-01")+".jsonl"), os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}
