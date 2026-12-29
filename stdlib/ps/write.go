package ps

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/titpetric/phpx/internal/phpval"
	"github.com/titpetric/phpx/modelutil"
	"github.com/titpetric/phpx/runner"
)

// fileAppend and lockEx are PHP's FILE_APPEND and LOCK_EX; the runtime ignores LOCK_EX.
const (
	fileAppend = 8 // FILE_APPEND
	lockEx     = 2 // LOCK_EX
)

func putContents(data any) (string, io.Reader, error) {
	switch d := data.(type) {
	case nil:
		return "", nil, nil
	case string:
		return d, nil, nil
	case []byte:
		return string(d), nil, nil
	case io.Reader:
		return "", d, nil
	}
	if modelutil.IsCollection(data) {
		parts, err := phpval.Strings(data)
		if err != nil {
			return "", nil, err
		}
		return strings.Join(parts, ""), nil, nil
	}
	return phpval.String(data), nil, nil
}

func registerWrites(rt *runner.Runtime, r filesRoot) {
	rt.SetConst("FILE_APPEND", int64(fileAppend))
	rt.SetConst("LOCK_EX", int64(lockEx))

	// file_put_contents writes $data to $filename and returns the number of
	// bytes written, or false on failure; $data may be a string, an array of
	// values or a readable stream, FILE_APPEND appends in place of truncating,
	// LOCK_EX does nothing. It refuses a path outside writable_paths.
	rt.RegisterFunc("file_put_contents", func(filename string, data any, args ...any) (any, error) {
		body, reader, err := putContents(data)
		if err != nil {
			return false, err
		}
		if scheme, ok := strings.CutPrefix(filename, "php://"); ok {
			if reader != nil {
				b, readErr := io.ReadAll(reader)
				if readErr != nil {
					return false, nil
				}
				body = string(b)
			}
			return writeStream(rt, scheme, body), nil
		}
		name, err := r.resolveWrite("file_put_contents", filename)
		if err != nil {
			return false, err
		}
		mode := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
		if len(args) > 0 && phpval.Int(args[0])&fileAppend != 0 {
			mode = os.O_CREATE | os.O_WRONLY | os.O_APPEND
		}
		f, err := os.OpenFile(name, mode, 0o644)
		if err != nil {
			return false, nil
		}
		var n int64
		if reader != nil {
			written, copyErr := io.Copy(f, reader)
			n, err = written, copyErr
		} else {
			written, writeErr := f.WriteString(body)
			n, err = int64(written), writeErr
		}
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return false, nil
		}
		return n, nil
	})

	// mkdir creates $directory and any missing parents; it ignores
	// $permissions and $recursive, and refuses a path outside writable_paths.
	rt.RegisterFunc("mkdir", func(directory string, permissions ...any) (bool, error) {
		name, err := r.resolveWrite("mkdir", directory)
		if err != nil {
			return false, err
		}
		if err := os.MkdirAll(name, 0o755); err != nil {
			rt.PhpxWarning(2, "mkdir(): "+phpxErrnoText(err))
			return false, nil
		}
		return true, nil
	})
	// unlink deletes $filename and reports success; it refuses a path outside
	// writable_paths.
	rt.RegisterFunc("unlink", func(filename string) (bool, error) {
		name, err := r.resolveWrite("unlink", filename)
		if err != nil {
			return false, err
		}
		return os.Remove(name) == nil, nil
	})
	// link makes $link a hard link to $target and reports success. The binding
	// exists for the same reason php's does: a string naming a real function
	// is a callable, and a library that probes a configuration value with
	// is_callable() has to see it. It enforces the arity php's does, because a
	// probing library also relies on the call failing for a value that is not
	// a pair of paths.
	rt.RegisterFunc("link", func(args ...any) (any, error) {
		if len(args) != 2 {
			return nil, &linkError{
				class:   "ArgumentCountError",
				message: fmt.Sprintf("link() expects exactly 2 arguments, %d given", len(args)),
			}
		}
		target, ok := args[0].(string)
		if !ok {
			return nil, &linkError{class: "TypeError", message: fmt.Sprintf("link(): Argument #1 ($target) must be of type string, %T given", args[0])}
		}
		linkName, ok := args[1].(string)
		if !ok {
			return nil, &linkError{class: "TypeError", message: fmt.Sprintf("link(): Argument #2 ($link) must be of type string, %T given", args[1])}
		}
		name, err := r.resolveWrite("link", linkName)
		if err != nil {
			return false, err
		}
		return os.Link(target, name) == nil, nil
	})
	// rmdir removes the empty directory $directory, resolved the way mkdir
	// resolves the one it made; it refuses a path outside writable_paths.
	rt.RegisterFunc("rmdir", func(directory string) (bool, error) {
		name, err := r.resolveWrite("rmdir", directory)
		if err != nil {
			return false, err
		}
		return os.Remove(name) == nil, nil
	})
	// symlink makes $link point at $target; it refuses a link outside
	// writable_paths.
	rt.RegisterFunc("symlink", func(target, link string) (bool, error) {
		name, err := r.resolveWrite("symlink", link)
		if err != nil {
			return false, err
		}
		return os.Symlink(target, name) == nil, nil
	})
	// touch creates a missing $filename and sets its access and modification
	// times to $mtime, or to now; it refuses a path outside writable_paths.
	rt.RegisterFunc("touch", func(filename string, mtime ...int64) (bool, error) {
		name, err := r.resolveWrite("touch", filename)
		if err != nil {
			return false, err
		}
		f, err := os.OpenFile(name, os.O_CREATE, 0o644)
		if err != nil {
			return false, nil
		}
		if err := f.Close(); err != nil {
			return false, nil
		}

		t := time.Now()
		if len(mtime) > 0 {
			t = time.Unix(mtime[0], 0)
		}
		return os.Chtimes(name, t, t) == nil, nil
	})

	// rename modifies both ends: it removes the source and creates the
	// destination. Both must be writable.
	rt.RegisterFunc("rename", func(from, to string) (bool, error) {
		src, err := r.resolveWrite("rename", from)
		if err != nil {
			return false, err
		}
		dst, err := r.resolveWrite("rename", to)
		if err != nil {
			return false, err
		}
		return moveFile(src, dst) == nil, nil
	})
	// copy only reads the source and it checks only the destination.
	rt.RegisterFunc("copy", func(from, to string) (bool, error) {
		dst, err := r.resolveWrite("copy", to)
		if err != nil {
			return false, err
		}
		return copyFile(r.resolve(from), dst) == nil, nil
	})

	// A PHP mode argument is a raw Unix mode, an octal literal like 0644, and
	// runner.FileMode is the same number: both ends of the configuration and
	// the script agree on the mode's meaning.
	rt.RegisterFunc("chmod", func(filename string, mode int64) (bool, error) {
		name, err := r.resolveWrite("chmod", filename)
		if err != nil {
			return false, err
		}
		return os.Chmod(name, runner.FileMode(mode).Mode()) == nil, nil
	})
	// PHP takes either a name or a numeric id for both of these, and leaves the
	// other half of the ownership alone, the meaning -1 holds for Chown.
	rt.RegisterFunc("chown", func(filename string, owner any) (bool, error) {
		name, err := r.resolveWrite("chown", filename)
		if err != nil {
			return false, err
		}
		uid, err := lookupUser(owner)
		if err != nil {
			return false, nil
		}
		return os.Chown(name, uid, -1) == nil, nil
	})
	// chgrp changes the group of $filename to $group, a name or a numeric id, leaving the owner alone.
	rt.RegisterFunc("chgrp", func(filename string, group any) (bool, error) {
		name, err := r.resolveWrite("chgrp", filename)
		if err != nil {
			return false, err
		}
		gid, err := lookupGroup(group)
		if err != nil {
			return false, nil
		}
		return os.Chown(name, -1, gid) == nil, nil
	})
}

func moveFile(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	if err := copyFile(src, dst); err != nil {
		return err
	}
	return os.Remove(src)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// linkError is the error php's link() raises for an argument it will not take.
type linkError struct {
	class   string
	message string
}

func (e *linkError) Error() string          { return e.message }
func (e *linkError) ThrowableClass() string { return e.class }
