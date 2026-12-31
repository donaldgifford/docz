package repo

import (
	"errors"
	"os"
	"runtime"
	"syscall"
	"testing"
)

// errPrivilegeNotHeld is Windows' ERROR_PRIVILEGE_NOT_HELD, which
// CreateSymbolicLink returns to a process without the symlink privilege.
// It is spelled as a number because the named constant exists only in the
// Windows build of package syscall.
const errPrivilegeNotHeld = syscall.Errno(1314)

// symlinkOrSkip links link to target. On Windows a process may lack the
// privilege to create a symlink at all, and a test of what docz does with
// one has nothing to run there, so that one failure skips. Every other
// failure, on any host, fails the test.
func symlinkOrSkip(t *testing.T, target, link string) {
	t.Helper()

	err := os.Symlink(target, link)
	if err == nil {
		return
	}

	if runtime.GOOS == "windows" && errors.Is(err, errPrivilegeNotHeld) {
		t.Skipf("no privilege to create a symlink: %v", err)
	}

	t.Fatal(err)
}
