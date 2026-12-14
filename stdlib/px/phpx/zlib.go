//go:build phpx

package phpx

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"errors"
	"io"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/runner"
)

// zlib.go is php's incremental zlib API: deflate_init and deflate_add,
// inflate_init and inflate_add, and the constants they take. A library that
// streams a compressed body one chunk at a time, such as ZipStream behind
// PhpSpreadsheet's XLSX writer, has no other route, and the one-shot gz*
// calls answer a whole buffer and cannot flush a ZIP entry before its end.
//
// The Go standard library has no context type, so the context a script holds
// is an instance of the registered DeflateContext (or InflateContext) class
// whose PhpxHost is the encoder state. The class exists so a library's
// `?DeflateContext` return type resolves, as ZipStream's does.

type phpxDeflate struct {
	writer io.WriteCloser
	buf    *bytes.Buffer
	closed bool
}

type phpxInflate struct {
	encoding int
	data     []byte
	out      int
}

func registerPhpxZlib(rt *runner.Runtime) {
	rt.RegisterClass(&model.Class{Name: "DeflateContext"})
	rt.RegisterClass(&model.Class{Name: "InflateContext"})
	rt.RegisterFunc("deflate_init", func(encoding int64, rest ...any) any {
		var opts any
		if len(rest) > 0 {
			opts = rest[0]
		}
		level := phpxZlibOption(opts, "level", -1)
		if level < -1 || level > 9 {
			return false
		}
		buf := &bytes.Buffer{}
		var writer io.WriteCloser
		var err error
		switch int(encoding) {
		case -15:
			writer, err = flate.NewWriter(buf, level)
		case 15:
			writer, err = zlib.NewWriterLevel(buf, level)
		case 31:
			writer, err = gzip.NewWriterLevel(buf, level)
		default:
			return false
		}
		if err != nil {
			return false
		}
		return phpxZlibObject(rt, "DeflateContext", &phpxDeflate{writer: writer, buf: buf})
	})
	rt.RegisterFunc("deflate_add", func(context any, data string, rest ...any) any {
		encoder, ok := phpxDeflateState(context)
		if !ok || encoder.closed {
			return false
		}
		if _, err := io.WriteString(encoder.writer, data); err != nil {
			return false
		}
		switch phpxZlibMode(rest) {
		case 4:
			if err := encoder.writer.Close(); err != nil {
				return false
			}
			encoder.closed = true
		case 1, 2, 3, 5:
			// php's PARTIAL_FLUSH is a no-op and BLOCK and the sync modes
			// emit what the encoder holds. Go offers one flush, the sync
			// one, and ZipStream only ever asks NO_FLUSH or FINISH.
			if err := phpxZlibFlush(encoder.writer); err != nil {
				return false
			}
		}
		out := string(encoder.buf.Bytes())
		encoder.buf.Reset()
		return out
	})
	rt.RegisterFunc("inflate_init", func(encoding int64, _ ...any) any {
		switch int(encoding) {
		case -15, 15, 31:
			return phpxZlibObject(rt, "InflateContext", &phpxInflate{encoding: int(encoding)})
		}
		return false
	})
	rt.RegisterFunc("inflate_add", func(context any, data string, rest ...any) any {
		decoder, ok := phpxInflateState(context)
		if !ok {
			return false
		}
		decoder.data = append(decoder.data, data...)
		plain, err := phpxInflateAll(decoder)
		if err != nil {
			return false
		}
		if decoder.out > len(plain) {
			decoder.out = len(plain)
		}
		out := string(plain[decoder.out:])
		decoder.out = len(plain)
		return out
	})
	rt.RegisterFunc("zlib_get_coding_type", func() any { return false })
}

func phpxZlibObject(rt *runner.Runtime, class string, state any) any {
	value, err := rt.PhpxNewWithoutConstructor(class)
	if err != nil {
		// A runtime reset drops the classes table back to the program's, and
		// the areas are installed once. A context asked for after a reset
		// names its class again rather than failing.
		rt.RegisterClass(&model.Class{Name: class})
		value, err = rt.PhpxNewWithoutConstructor(class)
		if err != nil {
			return false
		}
	}
	obj, ok := value.(*model.Object)
	if !ok {
		return false
	}
	obj.PhpxHost = state
	return obj
}

func phpxDeflateState(value any) (*phpxDeflate, bool) {
	obj, ok := value.(*model.Object)
	if !ok || obj == nil {
		return nil, false
	}
	state, ok := obj.PhpxHost.(*phpxDeflate)
	return state, ok
}

func phpxInflateState(value any) (*phpxInflate, bool) {
	obj, ok := value.(*model.Object)
	if !ok || obj == nil {
		return nil, false
	}
	state, ok := obj.PhpxHost.(*phpxInflate)
	return state, ok
}

func phpxInflateAll(decoder *phpxInflate) ([]byte, error) {
	var reader io.Reader
	var err error
	switch decoder.encoding {
	case -15:
		reader = flate.NewReader(bytes.NewReader(decoder.data))
	case 15:
		reader, err = zlib.NewReader(bytes.NewReader(decoder.data))
	case 31:
		reader, err = gzip.NewReader(bytes.NewReader(decoder.data))
	}
	if err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) {
			return nil, nil
		}
		return nil, err
	}
	if closer, ok := reader.(io.Closer); ok {
		defer closer.Close()
	}
	plain, err := io.ReadAll(reader)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return nil, err
	}
	return plain, nil
}

func phpxZlibFlush(writer io.WriteCloser) error {
	if flusher, ok := writer.(interface{ Flush() error }); ok {
		return flusher.Flush()
	}
	return nil
}

func phpxZlibMode(rest []any) int {
	if len(rest) == 0 {
		return 2
	}
	switch v := rest[0].(type) {
	case int:
		return v
	case int64:
		return int(v)
	case int32:
		return int(v)
	case float64:
		return int(v)
	}
	return 2
}

func phpxZlibOption(options any, name string, fallback int) int {
	var value any
	var ok bool
	switch m := options.(type) {
	case *model.Array:
		if m != nil {
			value, ok = m.Get(name)
		}
	case map[string]any:
		value, ok = m[name]
	}
	if !ok {
		return fallback
	}
	switch v := value.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case int32:
		return int(v)
	case float64:
		return int(v)
	}
	return fallback
}
