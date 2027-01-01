package ps

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"strings"

	"github.com/titpetric/phpx/runner"
)

func registerStreams(rt *runner.Runtime, r filesRoot) {
	// fopen opens $filename in $mode and returns a handle, or false on
	// failure. php://output is the script's output stream. php://input is the
	// raw request body, stdin in the cli SAPI. php://memory and php://temp are
	// buffers the script owns. fopen refuses a mode that can write outside
	// writable_paths.
	rt.RegisterFunc("pathinfo", phpxPathinfo)
	rt.RegisterFunc("stream_get_meta_data", phpxStreamMetaData)
	rt.RegisterFunc("fopen", func(filename, mode string, _ ...any) (any, error) {
		if handle, ok := phpxOpenData(filename); ok {
			return handle, nil
		}
		if scheme, ok := strings.CutPrefix(filename, "php://"); ok {
			switch scheme {
			case "output":
				return &outputStream{rt: rt}, nil
			case "input":
				return &inputStream{Reader: inputSource(rt)}, nil
			}
			if handle, ok, err := openWrapper(rt, scheme, mode); ok {
				if err != nil {
					return false, err
				}
				kind := "STDIO"
				switch scheme {
				case "memory":
					kind = "MEMORY"
				case "temp":
					kind = "TEMP"
				}
				rememberStream(handle, filename, "w+b", "PHP", kind, true)
				return handle, nil
			}
			// A scheme no wrapper answers for is false, PHP's answer for
			// a stream it cannot open: resolving the name would invent a
			// file called php:/filter instead. memory and temp are
			// wrappers of their own; see memory.go.
			return false, nil
		}
		name, isUpload := r.uploadPath(filename)
		if !isUpload {
			name = r.resolve(filename)
		}
		// fopen checks writable_paths only for a mode that can write. Opening
		// a file for reading is a read wherever it lives.
		if writes(mode) {
			if _, err := r.resolveWrite("fopen", filename); err != nil {
				return false, err
			}
		}
		f, err := openFile(name, mode)
		if err != nil {
			rt.PhpxWarning(2, "fopen("+filename+"): Failed to open stream: "+phpxErrnoText(err))
			return false, nil
		}
		rememberStream(f, filename, mode, "plainfile", "STDIO", true)
		return f, nil
	})
	// fwrite takes any writer, not just a handle fopen() produced: STDOUT and
	// STDERR are the process streams. A binding may pass PHP another io.Writer.
	rt.RegisterFunc("fwrite", func(stream io.Writer, s string) any {
		if stream == nil {
			return false
		}
		n, err := io.WriteString(stream, s)
		if err != nil {
			return false
		}
		return int64(n)
	})
	// ftruncate cuts the handle's file to $size bytes and reports whether the
	// call succeeded. A handle that is not a file, a pipe among them, answers
	// false as php does.
	rt.RegisterFunc("ftruncate", func(stream any, size int64) bool {
		trunc, ok := stream.(interface{ Truncate(int64) error })
		if !ok || size < 0 {
			return false
		}
		return trunc.Truncate(size) == nil
	})
	// fclose closes a handle fopen() returned and reports whether the close succeeded.
	rt.RegisterFunc("fclose", func(f any) bool {
		switch h := f.(type) {
		case *os.File:
			if h == nil {
				return false
			}
			// A tmpfile() handle owns its file: php removes it on close.
			forgetTempFile(h)
			return h.Close() == nil
		case *fileStream:
			if h == nil || h.File == nil {
				return false
			}
			// A tmpfile() handle owns its file: php removes it on close.
			forgetTempFile(h)
			return h.Close() == nil
		case *outputStream, *inputStream:
			// Closing the handle does not close the script's output or
			// its request body; PHP answers true for both.
			return true
		case io.Closer:
			// A wrapper's own handle, php://memory among them.
			return h.Close() == nil
		}
		return false
	})
	// stream_get_contents reads $stream whole, or $maxlength bytes from
	// $offset. A negative or absent value reads the rest from the current
	// position. It takes any reader, as fwrite takes any writer; STDIN
	// qualifies.
	rt.RegisterFunc("stream_get_contents", func(stream io.Reader, bounds ...any) (string, error) {
		length, offset := streamBounds(bounds)
		if seeker, ok := stream.(io.Seeker); ok && offset >= 0 {
			// php reads from where the handle sits when the seek fails: a pipe
			// takes no offset.
			_, _ = seeker.Seek(offset, io.SeekStart)
		}
		source := stream
		if length >= 0 {
			source = io.LimitReader(stream, length)
		}
		v, err := io.ReadAll(source)
		if err != nil {
			// php answers the empty string on a failed read and warns; the
			// error is not fatal. PHPUnit's isolated-process template reads
			// STDOUT under @ to collect a test's output, where the pipe is
			// write-only. The fork does not model error-control suppression,
			// so the failed read stays silent.
			return "", nil
		}
		return string(v), nil
	})
}

// outputStream writes to the runtime's current Output, as echo would at call time.
type outputStream struct {
	rt  *runner.Runtime
	pos int64
}

// Write sends the bytes wherever output goes, buffering included, and counts
// them: php's ftell() on php://output answers the bytes written.
func (o *outputStream) Write(p []byte) (int, error) {
	n, err := o.rt.Output().Write(p)
	o.pos += int64(n)
	return n, err
}

// Seek answers the current position and refuses a move, as php refuses one on
// php://output.
func (o *outputStream) Seek(offset int64, whence int) (int64, error) {
	if whence == io.SeekCurrent && offset == 0 {
		return o.pos, nil
	}
	return 0, errors.New("stream does not support seeking")
}

// inputStream is the php://input handle, named so fclose recognises it.
type inputStream struct {
	io.Reader
}

func inputSource(rt *runner.Runtime) io.Reader {
	if c, ok := runner.RequestContext(rt.Context()); ok && len(c.RawBody()) > 0 {
		return bytes.NewReader(c.RawBody())
	}
	if rt.SAPI() == "cli" {
		if in := rt.Stdin(); in != nil {
			return in
		}
	}
	return bytes.NewReader(nil)
}

func openMode(name, mode string) (*os.File, error) {
	switch strings.TrimSuffix(mode, "b") {
	case "r":
		// Read only, as PHP documents. A handle opened with "r" cannot write.
		// That mode lets writable_paths leave the path alone.
		return os.OpenFile(name, os.O_RDONLY, 0)
	case "r+":
		return os.OpenFile(name, os.O_RDWR, 0)
	case "a", "a+":
		return os.OpenFile(name, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0o644)
	case "c":
		return os.OpenFile(name, os.O_CREATE|os.O_WRONLY, 0o644)
	case "c+":
		return os.OpenFile(name, os.O_CREATE|os.O_RDWR, 0o644)
	case "x":
		return os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	case "x+":
		return os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o644)
	default: // "w", "w+"
		return os.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_RDWR, 0o644)
	}
}

func writes(mode string) bool {
	return strings.TrimSuffix(mode, "b") != "r"
}

// phpxErrnoText is the system's words for an open failure, as php prints them.
func phpxErrnoText(err error) string {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "No such file or directory"
	case errors.Is(err, fs.ErrPermission):
		return "Permission denied"
	case errors.Is(err, fs.ErrExist):
		return "File exists"
	}
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return strings.ToUpper(pe.Err.Error()[:1]) + pe.Err.Error()[1:]
	}
	return err.Error()
}
