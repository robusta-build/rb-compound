//go:build linux

package trace

func systemLoad() *float64 { return readProcLoad() }
