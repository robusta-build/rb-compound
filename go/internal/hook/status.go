package hook

import (
	"encoding/json"
	"os"
	"strings"
)

var statusLines = map[string]bool{
	"Status: DONE": true, "Status: DONE_WITH_CONCERNS": true, "Status: NEEDS_CONTEXT": true, "Status: BLOCKED": true,
}

const concernsPrefix = "Concerns: "

// validStatus reads the end of a report: a status line, or DONE_WITH_CONCERNS followed by its Concerns line.
func validStatus(report string) bool {
	lines := strings.Split(strings.ReplaceAll(report, "\r", ""), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		return false
	}
	last := lines[len(lines)-1]
	if statusLines[last] {
		return true
	}
	return strings.HasPrefix(last, concernsPrefix) && len(lines) >= 2 && lines[len(lines)-2] == "Status: DONE_WITH_CONCERNS"
}

// handbackMessage is the message of a SubagentHandback tool input, empty when absent.
func handbackMessage(input json.RawMessage) string {
	var in struct {
		Message string `json:"message"`
	}
	_ = json.Unmarshal(input, &in)
	return in.Message
}

// reportOf is the message of the last SubagentHandback of the transcript, else last_assistant_message.
func reportOf(ev Event) string {
	if message, ok := lastHandback(ev.AgentTranscriptPath); ok {
		return message
	}
	return ev.LastAssistantMessage
}

func lastHandback(path string) (message string, found bool) {
	if path == "" {
		return "", false
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	for _, line := range strings.Split(string(raw), "\n") {
		var entry struct {
			Message struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		var blocks []struct {
			Type  string          `json:"type"`
			Name  string          `json:"name"`
			Input json.RawMessage `json:"input"`
		}
		if json.Unmarshal([]byte(line), &entry) != nil || json.Unmarshal(entry.Message.Content, &blocks) != nil {
			continue
		}
		for _, b := range blocks {
			if b.Type == "tool_use" && b.Name == "SubagentHandback" {
				message, found = handbackMessage(b.Input), true
			}
		}
	}
	return message, found
}
