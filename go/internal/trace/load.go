package trace

import (
	"os"
	"strconv"
	"strings"
)

// SystemLoad is the 1-minute load average of the machine; nil on Windows and when unreadable.
func SystemLoad() *float64 {
	defer func() { _ = recover() }()
	return systemLoad()
}

func parseProcLoad(data []byte) *float64 {
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return nil
	}
	v, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return nil
	}
	return &v
}

func readProcLoad() *float64 {
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return nil
	}
	return parseProcLoad(data)
}
