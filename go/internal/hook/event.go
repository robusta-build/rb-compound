package hook

import "encoding/json"

// Event is the hook input, read once from stdin; a field of another type than expected reads as its zero value.
type Event struct {
	HookEventName        string
	SessionID            string
	Cwd                  string
	AgentID              string
	AgentType            string
	StopHookActive       bool
	Source               string
	LastAssistantMessage string
	BackgroundTasks      []json.RawMessage
	AgentTranscriptPath  string
	ToolName             string
	ToolInput            json.RawMessage
	Reason               string
	Prompt               string
	ToolResponse         json.RawMessage
	NotificationType     string
	ToolUseID            string
	Error                string
}

func parseEvent(stdin string) Event {
	var fields map[string]json.RawMessage
	if json.Unmarshal([]byte(stdin), &fields) != nil {
		return Event{}
	}
	text := func(key string) string {
		var v string
		_ = json.Unmarshal(fields[key], &v)
		return v
	}
	ev := Event{
		HookEventName:        text("hook_event_name"),
		SessionID:            text("session_id"),
		Cwd:                  text("cwd"),
		AgentID:              text("agent_id"),
		AgentType:            text("agent_type"),
		Source:               text("source"),
		LastAssistantMessage: text("last_assistant_message"),
		AgentTranscriptPath:  text("agent_transcript_path"),
		ToolName:             text("tool_name"),
		ToolInput:            fields["tool_input"],
		Reason:               text("reason"),
		Prompt:               text("prompt"),
		ToolResponse:         fields["tool_response"],
		NotificationType:     text("notification_type"),
		ToolUseID:            text("tool_use_id"),
		Error:                text("error"),
	}
	_ = json.Unmarshal(fields["stop_hook_active"], &ev.StopHookActive)
	_ = json.Unmarshal(fields["background_tasks"], &ev.BackgroundTasks)
	return ev
}
