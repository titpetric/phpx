package files

import (
	iofs "io/fs"
	"os"
	stdpath "path"
	"sort"
	"strings"
	"syscall"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/runner"
)

// registerStat installs the path questions, resolving each through the read resolver.
func registerStat(rt *runner.Runtime, r root) {
	// is_file reports whether $filename names an ordinary file, in the source
	// filesystem or on the host. A directory does not qualify. Nor does a
	// missing path.
	rt.RegisterFunc("is_file", func(filename string) bool {
		info, ok := r.stat(filename)
		return ok && info.Mode().IsRegular()
	})

	// stat and lstat answer php's 26-key array for a path; lstat does not
	// follow a final link.
	rt.RegisterFunc("stat", func(filename string) any { return phpxStat(os.Stat, r.resolve(filename)) })
	rt.RegisterFunc("lstat", func(filename string) any { return phpxStat(os.Lstat, r.resolve(filename)) })

	// is_dir reports whether $filename names a directory.
	rt.RegisterFunc("is_dir", func(filename string) bool {
		info, ok := r.stat(filename)
		return ok && info.IsDir()
	})

	// is_readable reports whether a script can open $filename for reading,
	// which here is whether it exists: a path inside the root is readable by
	// the process that is asking, and the source filesystem holds no
	// permission bits.
	rt.RegisterFunc("is_readable", func(filename string) bool {
		_, ok := r.stat(filename)
		return ok
	})

	// is_writable reports whether a script could write $filename, which reads
	// writable_paths and not the file mode; a path the allowlist refuses is
	// not writable whatever the host's permissions say. A path it allows is
	// writable even when the file does not exist yet. An empty path names
	// nothing, as it does for php.
	rt.RegisterFunc("is_writable", func(filename string) bool {
		if filename == "" {
			return false
		}
		_, err := r.resolveWrite("is_writable", filename)
		return err == nil
	})

	// is_executable reports whether $filename has an execute bit set on the
	// host; a file that exists only in the source filesystem is not
	// executable, because there is no file there to run.
	rt.RegisterFunc("is_executable", func(filename string) bool {
		info, err := os.Stat(r.resolve(filename))
		return err == nil && info.Mode().Perm()&0o111 != 0
	})

	// filesize returns the size of $filename in bytes, or false when nothing
	// is there.
	rt.RegisterFunc("filesize", func(filename string) any {
		info, ok := r.stat(filename)
		if !ok {
			return false
		}
		return info.Size()
	})

	// fileperms returns the mode bits of $filename, or false when nothing is
	// there. It follows a final link, as php does.
	rt.RegisterFunc("fileperms", func(filename string) any {
		info, ok := r.stat(filename)
		if !ok {
			return false
		}
		if st, ok := info.Sys().(*syscall.Stat_t); ok {
			return int64(st.Mode)
		}
		return int64(info.Mode().Perm())
	})

	// fileinode returns the inode number of $filename, or false when nothing
	// is there.
	rt.RegisterFunc("fileinode", func(filename string) any {
		info, ok := r.stat(filename)
		if !ok {
			return false
		}
		if st, ok := info.Sys().(*syscall.Stat_t); ok {
			return int64(st.Ino)
		}
		return false
	})

	// is_link reports whether $filename names a symlink, which lstat reads
	// without following it.
	rt.RegisterFunc("is_link", func(filename string) bool {
		info, err := os.Lstat(r.resolve(filename))
		return err == nil && info.Mode()&iofs.ModeSymlink != 0
	})

	// filetype returns "file", "dir" or "link" for the type $filename names,
	// or false when nothing is there; it answers "file" for the exotic types
	// php can name - fifo, block, char, socket - because nothing inside a
	// source filesystem can have that type.
	rt.RegisterFunc("filetype", func(filename string) any {
		info, ok := r.stat(filename)
		if !ok {
			return false
		}
		switch {
		case info.IsDir():
			return "dir"
		case info.Mode()&iofs.ModeSymlink != 0:
			return "link"
		}
		return "file"
	})

	// realpath returns $path written from the root, after resolving . and ..,
	// or false when nothing is there. php answers a host path. A runtime that
	// may serve its scripts out of an embedded tree has no host path to answer
	// with. This answers the spelling getcwd() and __DIR__ use.
	rt.RegisterFunc("realpath", func(path string) any {
		if _, ok := r.stat(path); !ok {
			return false
		}
		name, ok := r.fsPath(path)
		if !ok {
			return false
		}
		return "/" + strings.TrimPrefix(name, "/")
	})

	// scandir returns the names in the directory $directory, sorted, listing
	// "." and ".." first as php does; false when $directory is not a directory.
	rt.RegisterFunc("scandir", func(directory string) any {
		names, ok := r.readDir(directory)
		if !ok {
			return false
		}
		sort.Strings(names)

		out := make([]any, 0, len(names)+2)
		out = append(out, ".", "..")
		for _, name := range names {
			out = append(out, name)
		}
		return out
	})

	// pathinfo returns the parts of $path as an array of dirname, basename,
	// extension and filename; a path that has no extension dot returns no
	// extension key, which php omits. The call touches no filesystem and answers about a path
	// that does not exist.
	rt.RegisterFunc("pathinfo", func(path string) *model.Array {
		out := model.NewArraySize(4)
		out.Set("dirname", stdpath.Dir(strings.TrimRight(path, "/")))

		base := stdpath.Base(strings.TrimRight(path, "/"))
		out.Set("basename", base)

		if dot := strings.LastIndex(base, "."); dot > 0 {
			out.Set("extension", base[dot+1:])
			out.Set("filename", base[:dot])
			return out
		}
		out.Set("filename", base)
		return out
	})
}

// stat answers about a path through upload, source filesystem, then host.
func (r root) stat(p string) (iofs.FileInfo, bool) {
	if name, ok := r.uploadPath(p); ok {
		info, err := os.Stat(name)
		return info, err == nil
	}
	if info, err := r.statSource(p); err == nil {
		return info, true
	}
	info, err := os.Stat(r.resolve(p))
	return info, err == nil
}

// readDir lists a directory through the same order, false when not a directory.
func (r root) readDir(p string) ([]string, bool) {
	if source := r.sourceFS(); source != nil {
		if name, ok := r.fsPath(p); ok {
			if entries, err := iofs.ReadDir(source, strings.TrimPrefix(name, "/")); err == nil {
				return entryNames(entries), true
			}
		}
	}

	entries, err := os.ReadDir(r.resolve(p))
	if err != nil {
		return nil, false
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names, true
}

// entryNames is the same reduction for the source filesystem's entry type.
func entryNames(entries []iofs.DirEntry) []string {
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

// phpxStat builds the array stat() answers from the host's file information.
func phpxStat(stat func(string) (os.FileInfo, error), name string) any {
	info, err := stat(name)
	if err != nil {
		return false
	}
	var dev, ino, nlink, uid, gid, rdev, atime, ctime, blksize, blocks int64
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		dev, ino, nlink, uid, gid, rdev = int64(st.Dev), int64(st.Ino), int64(st.Nlink), int64(st.Uid), int64(st.Gid), int64(st.Rdev)
		atime, ctime, blksize, blocks = st.Atim.Sec, st.Ctim.Sec, int64(st.Blksize), int64(st.Blocks)
	}
	mode := int64(info.Mode().Perm())
	switch {
	case info.Mode()&os.ModeSymlink != 0:
		mode |= 0o120000
	case info.IsDir():
		mode |= 0o040000
	default:
		mode |= 0o100000
	}
	values := []struct {
		key string
		val int64
	}{
		{"dev", dev}, {"ino", ino}, {"mode", mode}, {"nlink", nlink}, {"uid", uid}, {"gid", gid}, {"rdev", rdev},
		{"size", info.Size()}, {"atime", atime}, {"mtime", info.ModTime().Unix()}, {"ctime", ctime},
		{"blksize", blksize}, {"blocks", blocks},
	}
	out := model.NewArray()
	for _, v := range values {
		out.Append(v.val)
	}
	for _, v := range values {
		out.Set(v.key, v.val)
	}
	return out
}
