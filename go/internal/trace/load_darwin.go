//go:build darwin

package trace

import (
	"encoding/binary"

	"golang.org/x/sys/unix"
)

// systemLoad reads `vm.loadavg`: three uint32 averages, padding, then the int64 fixed-point scale.
func systemLoad() *float64 {
	raw, err := unix.SysctlRaw("vm.loadavg")
	if err != nil || len(raw) < 24 {
		return nil
	}
	scale := binary.LittleEndian.Uint64(raw[16:24])
	if scale == 0 {
		return nil
	}
	v := float64(binary.LittleEndian.Uint32(raw[0:4])) / float64(scale)
	return &v
}
