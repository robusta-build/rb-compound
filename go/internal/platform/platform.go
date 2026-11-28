// Package platform — the five platforms of the plugin and the choice of one from a declared OS and architecture.
//
// Design: features/frontmatter/frontmatter-go/frontmatter-go.design.md
// Requirements: R-GOFOUNDATION-22, R-GOFOUNDATION-23
package platform

import (
	"fmt"
	"strings"
)

type Platform struct {
	OS   string // GOOS value
	Arch string // GOARCH value
}

var targets = []Platform{
	{"darwin", "amd64"},
	{"darwin", "arm64"},
	{"linux", "amd64"},
	{"windows", "amd64"},
	{"windows", "arm64"},
}

// declared maps "<os>/<arch>", lowercased as declared, to the target.
var declared = map[string]Platform{
	"darwin/x86_64": targets[0],
	"darwin/arm64":  targets[1],
	"linux/x86_64":  targets[2],
	"windows/amd64": targets[3],
	"windows/arm64": targets[4],
}

// Targets returns the five platforms, in build order.
func Targets() []Platform {
	return append([]Platform(nil), targets...)
}

// Select normalises a declared OS and architecture; the error names both as declared when no target matches.
func Select(os, arch string) (Platform, error) {
	if p, ok := declared[strings.ToLower(os)+"/"+strings.ToLower(arch)]; ok {
		return p, nil
	}
	return Platform{}, fmt.Errorf("no executable for %s/%s", os, arch)
}

// FileName is "rb-compound-<os>-<arch>", with ".exe" on windows.
func (p Platform) FileName() string {
	name := "rb-compound-" + p.OS + "-" + p.Arch
	if p.OS == "windows" {
		name += ".exe"
	}
	return name
}
