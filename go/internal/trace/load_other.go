//go:build !linux && !darwin

package trace

func systemLoad() *float64 { return nil }
