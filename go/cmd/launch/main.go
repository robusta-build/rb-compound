// Command launch — the Windows entry rb-compound.exe: starts the target of the declared architecture next to itself.
//
// Design: features/frontmatter/frontmatter-go/frontmatter-go.design.md
// Requirements: R-GOFOUNDATION-22, R-GOFOUNDATION-23, R-GOFOUNDATION-24, R-GOFOUNDATION-25, R-GOFOUNDATION-26
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/robusta-build/rb-compound/go/internal/platform"
)

// launch runs the target of a windows platform of the declared architecture and returns its exit code.
func launch(self, arch string, args []string, in io.Reader, out, errw io.Writer) int {
	p, err := platform.Select("windows", arch)
	if err != nil {
		fmt.Fprintln(errw, "rb-compound:", err)
		return 127
	}
	target := filepath.Join(filepath.Dir(self), p.FileName())
	info, err := os.Stat(target)
	if err != nil {
		fmt.Fprintf(errw, "rb-compound: no executable for windows/%s: %s absent\n", arch, p.FileName())
		return 127
	}
	if runtime.GOOS != "windows" && info.Mode()&0o111 == 0 {
		fmt.Fprintf(errw, "rb-compound: %s: execute permission missing\n", p.FileName())
		return 126
	}
	cmd := exec.Command(target, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = in, out, errw
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return ee.ExitCode()
		}
		fmt.Fprintf(errw, "rb-compound: %s: %v\n", p.FileName(), err)
		return 126
	}
	return 0
}

func main() {
	self, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "rb-compound:", err)
		os.Exit(127)
	}
	os.Exit(launch(self, os.Getenv("PROCESSOR_ARCHITECTURE"), os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
