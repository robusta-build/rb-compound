// Package rbcversion — the version of RB Compound of the executable, linked in by cmd/build.
//
// Design: features/agent-iteration-3/version-key/version-key.design.md
// Requirements: R-VERSIONKEY-01, R-VERSIONKEY-61, R-VERSIONKEY-63
package rbcversion

// Version is semver without the v of the tag: "0.1.0-rc.3".
type Version = string

// Key is the name of the key that opens the YAML documents the Go writes.
const Key = "rbc"

// Dev is the version of an executable built outside a tag.
const Dev Version = "0.0.0-dev"

// version is set at link time with -X; the initializer must stay a constant.
var version = Dev

// Current is the version cmd/build linked in, Dev when none; never empty.
func Current() Version {
	if version == "" {
		return Dev
	}
	return version
}
