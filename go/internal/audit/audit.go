// Package audit — the journal of the actions and interruptions of a session: one JSON line per event, appended to a month file.
//
// Design: features/agent-iteration-3/audit-journal/audit-journal.design.md
// Requirements: R-AUDITJOURNAL-21, R-AUDITJOURNAL-22, R-AUDITJOURNAL-23, R-AUDITJOURNAL-25, R-AUDITJOURNAL-44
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
)

// RelaunchWords are the prompts that relaunch a run, the only list in Go.
var RelaunchWords = []string{"lgtm", "lfg", "commit", "ok"}

// ErrTooLong is a line of 4096 bytes or more, newline included.
var ErrTooLong = errors.New("audit line too long")

const (
	folder  = "rbc-audit"
	maxLine = 4096
)

// Line is one journal entry; a nil pointer is written null, v is set by the journal.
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
		l.Agent, l.Verb, l.Target, l.Feature, l.Launcher, l.Run, l.AgentID}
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
