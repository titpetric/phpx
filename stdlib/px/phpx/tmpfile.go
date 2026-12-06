//go:build phpx

package phpx

import (
	"os"
	"syscall"

	"github.com/titpetric/phpx/internal/phpval"
	"github.com/titpetric/phpx/runner"
	"github.com/titpetric/phpx/stdlib/ps/files"
)

func init() {
	runner.RegisterArea(`Runtime\PX\Tmpfile`, registerTmpfile)
}

// registerTmpfile installs tmpfile() and umask(). The file stays on disk while
// the handle is open, as php's does, and files.RememberTempFile removes it when
// the handle closes or the run ends.
func registerTmpfile(rt *runner.Runtime) {
	rt.RegisterFunc("tmpfile", func() any {
		f, err := os.CreateTemp("", "php")
		if err != nil {
			return false
		}
		files.RememberTempFile(rt, f)
		return f
	})
	rt.RegisterFunc("umask", func(mask ...any) int64 {
		old := syscall.Umask(0)
		if len(mask) == 0 || mask[0] == nil {
			syscall.Umask(old)
		} else {
			syscall.Umask(int(phpval.Int(mask[0])) & 0o777)
		}
		return int64(old)
	})
}
