package config

import "strconv"

// AgentDefault is a workflow agent with the level the template proposes.
type AgentDefault struct {
	Name     string
	Proposed Level
}

var (
	top      = Level{"opus", "high"}
	light    = Level{"haiku", "low"}
	standard = Level{"sonnet", "medium"}
)

// agents is the table of the workflow agents of the glossary, in name order, kept equal to agents/ by a test.
var agents = []AgentDefault{
	{"boss", top}, {"bsman", standard}, {"bulkman", standard}, {"checkbot", standard}, {"codebot", standard},
	{"designman", top}, {"docman", light}, {"donebot", standard}, {"epicman", standard}, {"fixman", standard},
	{"reviewbot", top}, {"storyman", standard}, {"tddman", standard}, {"wkbot", standard},
}

// Agents lists the 14 workflow agents with their proposed level, in name order.
func Agents() []AgentDefault { return append([]AgentDefault(nil), agents...) }

func knownAgent(name string) bool {
	for _, a := range agents {
		if a.Name == name {
			return true
		}
	}
	return false
}

// AgentValues gives the model and the effort of each workflow agent, source session for a field rbc.yaml does not set.
func AgentValues(c Config) []Value {
	var out []Value
	for _, a := range agents {
		l := c.Agents[a.Name]
		out = append(out, field("agents."+a.Name+".model", string(l.Model)), field("agents."+a.Name+".effort", string(l.Effort)))
	}
	return out
}

func field(key, value string) Value {
	if value == "" {
		return Value{Key: key, Source: Session}
	}
	return Value{Key: key, Source: FromFile, Value: value}
}

// StoryValues gives the effective stories options: stories.ticketRequired, false by default.
func StoryValues(c Config) []Value {
	if c.Stories.TicketRequired == nil {
		return []Value{{Key: "stories.ticketRequired", Source: Default, Value: "false"}}
	}
	return []Value{{Key: "stories.ticketRequired", Source: FromFile, Value: strconv.FormatBool(*c.Stories.TicketRequired)}}
}

// AuditValues is the effective audit switch: false by default.
func AuditValues(c Config) Value {
	if c.Audit == nil {
		return Value{Key: "audit", Source: Default, Value: "false"}
	}
	return Value{Key: "audit", Source: FromFile, Value: strconv.FormatBool(*c.Audit)}
}
