//go:build phpx

package phpx

import (
	"os"
	"syscall"

	"github.com/titpetric/phpx/runner"
)

func init() {
	runner.RegisterArea(`Runtime\PX\Posix`, registerPosix)
}

// registerPosix installs the posix identity functions a library probes to
// learn the user its process runs as.
func registerPosix(rt *runner.Runtime) {
	// posix_geteuid returns the effective user id of the running process.
	rt.RegisterFunc("posix_geteuid", func() int64 { return int64(os.Geteuid()) })
	// posix_getegid returns the effective group id of the running process.
	rt.RegisterFunc("posix_getegid", func() int64 { return int64(os.Getegid()) })
	// posix_getuid returns the real user id of the running process.
	rt.RegisterFunc("posix_getuid", func() int64 { return int64(os.Getuid()) })
	// posix_getgid returns the real group id of the running process.
	rt.RegisterFunc("posix_getgid", func() int64 { return int64(os.Getgid()) })
	// posix_kill sends a signal to a process id, with 0 probing whether it
	// exists, and answers false when the kernel refuses the signal.
	rt.RegisterFunc("posix_kill", func(pid, signal int64) bool {
		return syscall.Kill(int(pid), syscall.Signal(signal)) == nil
	})
}
