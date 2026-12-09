//go:build phpx

package phpx

import (
	"encoding/base64"
	"io"
	"reflect"
	"sync"

	"github.com/titpetric/phpx/internal/phpval"
	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/runner"
)

// The stream filter registry is what composer's autoload files reach for: a
// package registers a filter class at load time and the application never
// appends it. The name and class are recorded and stream_get_filters() reports
// the name, as php does.
//
// A filter appended to a stream lives in a chain beside the handle, and the
// read and write bindings consult the chain before the handle itself. The
// handle is the Go value the script holds, so nothing replaces the variable the
// script passes to fwrite or fread.
var streamFilters struct {
	sync.Mutex
	byRuntime map[*runner.Runtime]*filterRegistry
}

type filterRegistry struct {
	sync.Mutex
	names   []string
	classes map[string]string
}

// filtersFor answers the registry of one runtime, making it on first use.
func filtersFor(rt *runner.Runtime) *filterRegistry {
	streamFilters.Lock()
	defer streamFilters.Unlock()
	if streamFilters.byRuntime == nil {
		streamFilters.byRuntime = map[*runner.Runtime]*filterRegistry{}
	}
	registry, ok := streamFilters.byRuntime[rt]
	if !ok {
		registry = &filterRegistry{classes: map[string]string{}}
		streamFilters.byRuntime[rt] = registry
	}
	return registry
}

// filterClass answers the class registered for a filter name.
func filterClass(rt *runner.Runtime, name string) (string, bool) {
	registry := filtersFor(rt)
	registry.Lock()
	defer registry.Unlock()
	class, ok := registry.classes[name]
	return class, ok
}

// The read_write flags stream_filter_append takes. Zero is php's default and
// means both directions, which is STREAM_FILTER_ALL.
const (
	filterRead  int64 = 1
	filterWrite int64 = 2
	filterAll   int64 = 3
)

// streamChains maps a stream handle to the filters attached to it. A handle is
// the Go value a script holds, so the chain is keyed by that value and every
// read and write reaches it through the same key.
var streamChains sync.Map // any -> *filterChain

// chainKey answers the stream as a map key, refusing a value with no identity.
func chainKey(stream any) (any, bool) {
	if stream == nil {
		return nil, false
	}
	t := reflect.TypeOf(stream)
	if t == nil || !t.Comparable() {
		return nil, false
	}
	return stream, true
}

// chainFor answers the chain attached to a stream.
func chainFor(stream any) (*filterChain, bool) {
	key, ok := chainKey(stream)
	if !ok {
		return nil, false
	}
	v, ok := streamChains.Load(key)
	if !ok {
		return nil, false
	}
	return v.(*filterChain), true
}

// forgetChain drops a stream's filters, as fclose does.
func forgetChain(stream any) {
	if key, ok := chainKey(stream); ok {
		streamChains.Delete(key)
	}
}

// filterChain is the ordered filters attached to one stream. Its read side is a
// filterReader the read bindings consult. A chain with no read filter hands the
// handle to the binding unchanged.
type filterChain struct {
	rt      *runner.Runtime
	stream  any
	filters []*streamFilter
	reader  *filterReader

	mu     sync.Mutex
	writer io.Writer
}

// streamFilter is one append: its name, the class that answers it (empty for a
// built-in), the directions it applies to, and a state per direction.
type streamFilter struct {
	name   string
	class  string
	mode   int64
	params any
	handle *streamFilterHandle
	read   *filterState
	write  *filterState
}

// filterState is one direction of one filter: the instance of a user filter, or
// the buffer a stateful built-in carries between calls.
type filterState struct {
	filter   *streamFilter
	rt       *runner.Runtime
	instance *model.Object
	buf      []byte
	col      int
	lineLen  int
	lineEnd  string
}

// streamFilterHandle is what stream_filter_append answers, php's filter
// resource. It names the filter so stream_filter_remove can detach it.
type streamFilterHandle struct {
	chain  *filterChain
	filter *streamFilter
}

// PhpxResource marks the handle as a php resource to is_resource().
func (*streamFilterHandle) PhpxResource() {}

// newChain makes the chain a first append attaches to a stream.
func newChain(rt *runner.Runtime, stream any) *filterChain {
	c := &filterChain{rt: rt, stream: stream}
	if w, ok := stream.(io.Writer); ok {
		c.writer = w
	}
	return c
}

// hasRead reports whether a read binding has to go through the chain.
func (c *filterChain) hasRead() bool {
	for _, f := range c.filters {
		if f.mode&filterRead != 0 && f.read != nil {
			return true
		}
	}
	return false
}

// hasWrite reports whether a write binding has to go through the chain.
func (c *filterChain) hasWrite() bool {
	for _, f := range c.filters {
		if f.mode&filterWrite != 0 && f.write != nil {
			return true
		}
	}
	return false
}

// readerFor answers the filtered view of the stream, making it once.
func (c *filterChain) readerFor(stream io.Reader) *filterReader {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.reader == nil {
		c.reader = &filterReader{chain: c, source: stream}
	}
	return c.reader
}

// applyWriteFrom runs data through every write filter from index from on.
func (c *filterChain) applyWriteFrom(from int, data []byte) ([]byte, error) {
	for i := from; i < len(c.filters); i++ {
		f := c.filters[i]
		if f.mode&filterWrite == 0 || f.write == nil {
			continue
		}
		var err error
		if f.class == "" {
			data = f.write.transform(data, false)
		} else {
			data, err = f.write.applyUser(f, data, false)
			if err != nil {
				return nil, err
			}
		}
	}
	return data, nil
}

// filterWrite runs a write through the chain.
func (c *filterChain) filterWrite(p []byte) ([]byte, error) {
	return c.applyWriteFrom(0, p)
}

// flushWrite sends each write filter's close call, feeds what it emits through
// the filters after it, and writes the result to the stream.
func (c *filterChain) flushWrite() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	var data []byte
	var first error
	for i, f := range c.filters {
		if f.mode&filterWrite == 0 || f.write == nil {
			continue
		}
		var out []byte
		var err error
		if f.class == "" {
			out = f.write.transform(data, true)
		} else {
			out, err = f.write.applyUser(f, data, true)
		}
		if err != nil && first == nil {
			first = err
		}
		if data, err = c.applyWriteFrom(i+1, out); err != nil && first == nil {
			first = err
		}
	}
	if len(data) > 0 && c.writer != nil {
		if _, err := c.writer.Write(data); err != nil && first == nil {
			first = err
		}
	}
	return first
}

// flushFilter sends one filter's close call and writes what it emits through
// the filters after it, which is what stream_filter_remove does.
func (c *filterChain) flushFilter(f *streamFilter) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if f.write == nil || f.mode&filterWrite == 0 {
		return
	}
	var out []byte
	if f.class == "" {
		out = f.write.transform(nil, true)
	} else {
		out, _ = f.write.applyUser(f, nil, true)
	}
	index := -1
	for i, existing := range c.filters {
		if existing == f {
			index = i
			break
		}
	}
	if index < 0 {
		return
	}
	data, _ := c.applyWriteFrom(index+1, out)
	if len(data) > 0 && c.writer != nil {
		_, _ = c.writer.Write(data)
	}
}

// closeFilters calls onClose on every user filter instance the chain holds.
func (c *filterChain) closeFilters() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, f := range c.filters {
		for _, st := range []*filterState{f.read, f.write} {
			if st == nil || st.instance == nil {
				continue
			}
			_, _, _ = c.rt.PhpxCallMethod(st.instance, "onClose")
		}
	}
}

// applyRead runs data through every read filter, flushing a stateful built-in
// when the stream reached its end.
func (c *filterChain) applyRead(p []byte, flush bool) ([]byte, error) {
	data := p
	for _, f := range c.filters {
		if f.mode&filterRead == 0 || f.read == nil {
			continue
		}
		var err error
		if f.class == "" {
			data = f.read.transform(data, flush)
		} else {
			data, err = f.read.applyUser(f, data, flush)
			if err != nil {
				return nil, err
			}
		}
	}
	return data, nil
}

// filterReader is the read side of a chain: it pulls from the stream, runs the
// read filters, and serves the result in the sizes a caller asks for.
type filterReader struct {
	chain   *filterChain
	source  io.Reader
	pending []byte
	eof     bool
}

// Read fills p with filtered bytes, reaching io.EOF once the stream and the
// filters are both drained.
func (r *filterReader) Read(p []byte) (int, error) {
	for len(r.pending) == 0 {
		if r.eof {
			return 0, io.EOF
		}
		buf := make([]byte, 8192)
		n, err := r.source.Read(buf)
		if n > 0 {
			out, ferr := r.chain.applyRead(buf[:n], false)
			if ferr != nil {
				return 0, ferr
			}
			r.pending = append(r.pending, out...)
		}
		// A stream raises its own end flag on the short read that reached it,
		// before the next read answers io.EOF. The filter's tail flushes on
		// that flag as it does on the error.
		if err == nil {
			if at, ok := r.source.(interface{ AtEOF() bool }); ok && at.AtEOF() {
				err = io.EOF
			}
		}
		if err != nil {
			r.eof = true
			out, ferr := r.chain.applyRead(nil, true)
			if ferr != nil {
				return 0, ferr
			}
			r.pending = append(r.pending, out...)
			if len(r.pending) == 0 {
				return 0, io.EOF
			}
		}
	}
	n := copy(p, r.pending)
	r.pending = r.pending[n:]
	return n, nil
}

// AtEOF reports php's end flag: the read that ran out of bytes, once the
// filtered output is drained too. The stream's own flag counts, because a
// short read raises it before the next read answers io.EOF.
func (r *filterReader) AtEOF() bool {
	if len(r.pending) > 0 {
		return false
	}
	if r.eof {
		return true
	}
	if at, ok := r.source.(interface{ AtEOF() bool }); ok {
		return at.AtEOF()
	}
	return false
}

// transform runs one built-in over data, keeping the state a chunk boundary
// needs. flush tells a stateful built-in to emit its tail.
func (s *filterState) transform(p []byte, flush bool) []byte {
	switch s.filter.name {
	case "string.toupper":
		return mapBytes(p, func(b byte) byte {
			if b >= 'a' && b <= 'z' {
				return b - 32
			}
			return b
		})
	case "string.tolower":
		return mapBytes(p, func(b byte) byte {
			if b >= 'A' && b <= 'Z' {
				return b + 32
			}
			return b
		})
	case "string.rot13":
		return mapBytes(p, func(b byte) byte {
			switch {
			case b >= 'a' && b <= 'z':
				return 'a' + (b-'a'+13)%26
			case b >= 'A' && b <= 'Z':
				return 'A' + (b-'A'+13)%26
			}
			return b
		})
	case "string.strip_tags":
		return s.stripTags(p, flush)
	case "convert.base64-encode":
		return s.base64Encode(p, flush)
	case "convert.base64-decode":
		return s.base64Decode(p, flush)
	}
	return p
}

// mapBytes copies p through fn.
func mapBytes(p []byte, fn func(byte) byte) []byte {
	out := make([]byte, len(p))
	for i, b := range p {
		out[i] = fn(b)
	}
	return out
}

// stripTags removes <...> from a byte stream, holding a tag that spans chunks.
func (s *filterState) stripTags(p []byte, flush bool) []byte {
	data := append(s.buf, p...)
	s.buf = nil
	var out []byte
	inTag := false
	start := 0
	for i := 0; i < len(data); i++ {
		if inTag {
			if data[i] == '>' {
				inTag = false
			}
			continue
		}
		if data[i] == '<' {
			inTag = true
			start = i
			continue
		}
		out = append(out, data[i])
	}
	if inTag && !flush {
		// A tag that has not closed ends where the chunk ends. The next call
		// continues it from its opening bracket.
		s.buf = append(s.buf, data[start:]...)
	}
	return out
}

// base64Encode encodes in groups of three bytes, which only a flush completes
// with padding, and wraps every lineLen characters when one is set.
func (s *filterState) base64Encode(p []byte, flush bool) []byte {
	s.buf = append(s.buf, p...)
	n := len(s.buf) / 3 * 3
	var out []byte
	if n > 0 {
		out = s.wrapBase64(base64.StdEncoding.EncodeToString(s.buf[:n]))
		s.buf = append(s.buf[:0], s.buf[n:]...)
	}
	if flush && len(s.buf) > 0 {
		out = append(out, s.wrapBase64(base64.StdEncoding.EncodeToString(s.buf))...)
		s.buf = s.buf[:0]
	}
	return out
}

// wrapBase64 inserts the line break between lines of lineLen characters, never
// after the last, as php's filter does.
func (s *filterState) wrapBase64(enc string) []byte {
	if s.lineLen <= 0 {
		return []byte(enc)
	}
	var out []byte
	for len(enc) > 0 {
		if s.col == s.lineLen {
			out = append(out, s.lineEnd...)
			s.col = 0
		}
		n := s.lineLen - s.col
		if n > len(enc) {
			n = len(enc)
		}
		out = append(out, enc[:n]...)
		enc = enc[n:]
		s.col += n
	}
	return out
}

// base64Decode drops the whitespace php's decoder ignores and decodes whole
// groups, keeping a partial one for the next call.
func (s *filterState) base64Decode(p []byte, flush bool) []byte {
	for _, b := range p {
		switch b {
		case '\r', '\n', ' ', '\t':
			continue
		}
		s.buf = append(s.buf, b)
	}
	n := len(s.buf) / 4 * 4
	var out []byte
	if n > 0 {
		if d, err := base64.StdEncoding.DecodeString(string(s.buf[:n])); err == nil {
			out = d
		}
		s.buf = append(s.buf[:0], s.buf[n:]...)
	}
	if flush && len(s.buf) > 0 {
		if d, err := base64.RawStdEncoding.DecodeString(string(s.buf)); err == nil {
			out = append(out, d...)
		}
		s.buf = s.buf[:0]
	}
	return out
}

// applyUser runs a php_user_filter instance over data and answers what it
// appended to the output brigade. The input arrives as one bucket, which is the
// shape php's filter() loop consumes.
func (s *filterState) applyUser(f *streamFilter, data []byte, closing bool) ([]byte, error) {
	if s.instance == nil {
		return data, nil
	}
	in := &bucketBrigade{}
	if len(data) > 0 {
		in.buckets = append(in.buckets, newBucket(data))
	}
	out := &bucketBrigade{}
	cell := &model.Cell{V: int64(0)}
	ref := &model.RefArg{Value: int64(0), Make: func() *model.Cell { return cell }}
	status, ok, err := s.rt.PhpxCallMethod(s.instance, "filter", in, out, ref, closing)
	if err != nil {
		return nil, err
	}
	if !ok {
		return data, nil
	}
	switch phpval.Int(status) {
	case 0: // PSFS_ERR_FATAL
		return nil, &streamFilterError{message: "stream filter " + f.name + " failed"}
	case 1: // PSFS_FEED_ME: the filter kept the data for more
		return nil, nil
	}
	var collected []byte
	for _, bucket := range out.buckets {
		if v, ok := bucket.Prop("data"); ok {
			if text, ok := v.(string); ok {
				collected = append(collected, text...)
			}
		}
	}
	return collected, nil
}

// bucketBrigade is the $in and $out a user filter sees. php calls them filter
// resources. A script reads them through stream_bucket_make_writeable and
// stream_bucket_append.
type bucketBrigade struct {
	buckets []*model.Object
}

// PhpxResource marks a brigade as a php resource.
func (*bucketBrigade) PhpxResource() {}

// bucketResource marks a bucket's own name as the resource php names it.
type bucketResource struct{}

// PhpxResource marks a bucket as a php resource.
func (*bucketResource) PhpxResource() {}

// newBucket answers php's userfilter bucket: the data, its length, and a name.
func newBucket(data []byte) *model.Object {
	b := model.NewStdClass()
	b.SetProp("data", string(data))
	b.SetProp("datalen", int64(len(data)))
	b.SetProp("bucket", &bucketResource{})
	return b
}

func init() {
	runner.PhpxRegisterLate(registerStreamFilters)
}

// registerStreamFilters installs stream_filter_register, the append and remove
// family, the bucket API, and the read and write seams the filters sit on.
func registerStreamFilters(rt *runner.Runtime) {
	registerFilterRegistry(rt)
	registerFilterHandles(rt)
	registerBucketAPI(rt)
	installFilterSeams(rt)
}

// registerFilterRegistry installs stream_filter_register().
func registerFilterRegistry(rt *runner.Runtime) {
	// stream_filter_register records the class that answers a filter name and
	// answers false for a name that already has one, as php does. An empty
	// name or class is php's ValueError, numbered as php numbers it.
	rt.RegisterFunc("stream_filter_register", func(name string, class string) (bool, error) {
		if name == "" {
			return false, &valueError{"stream_filter_register(): Argument #1 ($filter_name) must be a non-empty string"}
		}
		if class == "" {
			return false, &valueError{"stream_filter_register(): Argument #2 ($class) must be a non-empty string"}
		}
		registry := filtersFor(rt)
		registry.Lock()
		defer registry.Unlock()
		for _, existing := range registry.names {
			if existing == name {
				return false, nil
			}
		}
		registry.names = append(registry.names, name)
		registry.classes[name] = class
		return true, nil
	})
}

// registerFilterHandles installs stream_filter_append, stream_filter_prepend
// and stream_filter_remove.
func registerFilterHandles(rt *runner.Runtime) {
	appendFilter := func(prepend bool) func(stream any, name string, rest ...any) (any, error) {
		return func(stream any, name string, rest ...any) (any, error) {
			return phpxStreamFilterAttach(rt, stream, name, rest, prepend)
		}
	}
	rt.RegisterFunc("stream_filter_append", appendFilter(false))
	rt.RegisterFunc("stream_filter_prepend", appendFilter(true))
	rt.RegisterFunc("stream_filter_remove", func(handle any) bool {
		h, ok := handle.(*streamFilterHandle)
		if !ok {
			return false
		}
		return h.chain.detach(h.filter)
	})
}

// phpxStreamFilterAttach builds the filter an append names, instantiates a user
// class, and puts it in the stream's chain.
func phpxStreamFilterAttach(rt *runner.Runtime, stream any, name string, rest []any, prepend bool) (any, error) {
	if !runner.PhpxIsResource(stream) {
		return false, &streamTypeError{message: "stream_filter_append(): Argument #1 ($stream) must be of type resource, " + phpStreamTypeName(stream) + " given"}
	}
	mode := filterAll
	var params any
	if len(rest) > 0 && rest[0] != nil {
		mode = phpval.Int(rest[0])
	}
	if mode == 0 {
		mode = filterAll
	}
	if len(rest) > 1 {
		params = rest[1]
	}
	f := &streamFilter{name: name, mode: mode, params: params}
	if class, ok := filterClass(rt, name); ok {
		f.class = class
	} else if !isBuiltinFilter(name) {
		rt.PhpxWarning(2, "stream_filter_append(): Unable to locate filter \""+name+"\"")
		return false, nil
	}
	key, ok := chainKey(stream)
	if !ok {
		return false, nil
	}
	var chain *filterChain
	if existing, ok := streamChains.Load(key); ok {
		chain = existing.(*filterChain)
	} else {
		chain = newChain(rt, stream)
		streamChains.Store(key, chain)
	}
	for _, direction := range []int64{filterRead, filterWrite} {
		if mode&direction == 0 {
			continue
		}
		state := &filterState{filter: f, rt: rt}
		if f.name == "convert.base64-encode" {
			state.lineLen, state.lineEnd = base64Params(params)
		}
		if f.class != "" {
			instance, err := rt.PhpxNewWithoutConstructor(f.class)
			if err != nil {
				rt.PhpxWarning(2, "stream_filter_append(): User-filter \""+name+"\" requires class \""+f.class+"\", but that class is not defined")
				rt.PhpxWarning(2, "stream_filter_append(): Unable to create or locate filter \""+name+"\"")
				if len(chain.filters) == 0 {
					streamChains.Delete(key)
				}
				return false, nil
			}
			obj, ok := instance.(*model.Object)
			if !ok {
				return false, nil
			}
			obj.SetProp("filtername", name)
			obj.SetProp("params", params)
			obj.SetProp("stream", stream)
			state.instance = obj
			if created, found, err := rt.PhpxCallMethod(obj, "onCreate"); err != nil {
				return false, err
			} else if found && created == false {
				return false, nil
			}
		}
		if direction == filterRead {
			f.read = state
		} else {
			f.write = state
		}
	}
	handle := &streamFilterHandle{chain: chain, filter: f}
	f.handle = handle
	chain.mu.Lock()
	if prepend {
		chain.filters = append([]*streamFilter{f}, chain.filters...)
	} else {
		chain.filters = append(chain.filters, f)
	}
	chain.mu.Unlock()
	return handle, nil
}

// detach removes one filter, flushing a write filter before it goes.
func (c *filterChain) detach(f *streamFilter) bool {
	c.flushFilter(f)
	c.mu.Lock()
	index := -1
	for i, existing := range c.filters {
		if existing == f {
			index = i
			break
		}
	}
	if index < 0 {
		c.mu.Unlock()
		return false
	}
	c.filters = append(c.filters[:index], c.filters[index+1:]...)
	empty := len(c.filters) == 0
	c.mu.Unlock()
	for _, st := range []*filterState{f.read, f.write} {
		if st != nil && st.instance != nil {
			_, _, _ = c.rt.PhpxCallMethod(st.instance, "onClose")
		}
	}
	if empty {
		forgetChain(c.stream)
	}
	return true
}

// registerBucketAPI installs the bucket functions a user filter reads its $in
// and fills its $out with.
func registerBucketAPI(rt *runner.Runtime) {
	rt.RegisterFunc("stream_bucket_make_writeable", func(in any) any {
		brigade, ok := in.(*bucketBrigade)
		if !ok || len(brigade.buckets) == 0 {
			return nil
		}
		bucket := brigade.buckets[0]
		brigade.buckets = brigade.buckets[1:]
		return bucket
	})
	rt.RegisterFunc("stream_bucket_prepend", func(out any, bucket any) {
		brigade, ok := out.(*bucketBrigade)
		if !ok {
			return
		}
		if b, ok := bucket.(*model.Object); ok {
			brigade.buckets = append([]*model.Object{b}, brigade.buckets...)
		}
	})
	rt.RegisterFunc("stream_bucket_append", func(out any, bucket any) {
		brigade, ok := out.(*bucketBrigade)
		if !ok {
			return
		}
		if b, ok := bucket.(*model.Object); ok {
			brigade.buckets = append(brigade.buckets, b)
		}
	})
	rt.RegisterFunc("stream_bucket_new", func(_ any, buffer string) any {
		return newBucket([]byte(buffer))
	})
}

// installFilterSeams teaches the read and write bindings to consult a chain.
// Each binding keeps the function it replaced and hands it the handle when no
// filter applies, so a stream without filters behaves as it did.
func installFilterSeams(rt *runner.Runtime) {
	if prior, ok := rt.Callable("fwrite"); ok {
		rt.RegisterFunc("fwrite", func(stream io.Writer, s string, rest ...any) (any, error) {
			if len(rest) > 0 {
				if n, ok := writeLength(rest[0]); ok {
					if n <= 0 {
						s = ""
					} else if n < int64(len(s)) {
						s = s[:n]
					}
				}
			}
			chain, found := chainFor(stream)
			if !found || !chain.hasWrite() {
				return prior(stream, s)
			}
			out, err := chain.filterWrite([]byte(s))
			if err != nil {
				return false, err
			}
			if len(out) > 0 {
				if _, err := stream.Write(out); err != nil {
					return false, nil
				}
			}
			return int64(len(s)), nil
		})
	}
	if prior, ok := rt.Callable("fread"); ok {
		rt.RegisterFunc("fread", func(stream io.Reader, length int64) any {
			chain, found := chainFor(stream)
			if !found || !chain.hasRead() {
				res, _ := prior(stream, length)
				return res
			}
			res, _ := prior(chain.readerFor(stream), length)
			return res
		})
	}
	if prior, ok := rt.Callable("fgets"); ok {
		rt.RegisterFunc("fgets", func(stream io.Reader, length ...int64) any {
			chain, found := chainFor(stream)
			target := stream
			if found && chain.hasRead() {
				target = chain.readerFor(stream)
			}
			args := []any{target}
			for _, limit := range length {
				args = append(args, limit)
			}
			res, _ := prior(args...)
			return res
		})
	}
	if prior, ok := rt.Callable("stream_get_contents"); ok {
		rt.RegisterFunc("stream_get_contents", func(stream io.Reader, bounds ...any) (string, error) {
			chain, found := chainFor(stream)
			target := stream
			if found && chain.hasRead() {
				target = chain.readerFor(stream)
			}
			args := append([]any{target}, bounds...)
			res, err := prior(args...)
			text, _ := res.(string)
			return text, err
		})
	}
	if prior, ok := rt.Callable("feof"); ok {
		rt.RegisterFunc("feof", func(stream any) bool {
			chain, found := chainFor(stream)
			if !found || !chain.hasRead() {
				res, _ := prior(stream)
				atEnd, _ := res.(bool)
				return atEnd
			}
			reader, ok := stream.(io.Reader)
			if !ok {
				return false
			}
			res, _ := prior(chain.readerFor(reader))
			atEnd, _ := res.(bool)
			return atEnd
		})
	}
	if prior, ok := rt.Callable("fclose"); ok {
		rt.RegisterFunc("fclose", func(h any) bool {
			if chain, found := chainFor(h); found {
				_ = chain.flushWrite()
				chain.closeFilters()
				forgetChain(h)
			}
			res, _ := prior(h)
			closed, _ := res.(bool)
			return closed
		})
	}
	if prior, ok := rt.Callable("get_resource_type"); ok {
		rt.RegisterFunc("get_resource_type", func(v any) string {
			switch v.(type) {
			case *streamFilterHandle:
				return "stream filter"
			case *bucketBrigade:
				return "stream filter"
			case *bucketResource:
				return "userfilter.bucket"
			}
			res, _ := prior(v)
			name, _ := res.(string)
			return name
		})
	}
}

func writeLength(v any) (int64, bool) {
	switch n := runner.PhpxUnwrapHost(v).(type) {
	case int64:
		return n, true
	case int:
		return int64(n), true
	case float64:
		return int64(n), true
	}
	return 0, false
}

// isBuiltinFilter reports whether the name is one the fork answers itself.
func isBuiltinFilter(name string) bool {
	switch name {
	case "string.toupper", "string.tolower", "string.rot13", "string.strip_tags",
		"convert.base64-encode", "convert.base64-decode":
		return true
	}
	return false
}

// phpStreamTypeName names a value the way php's TypeError names it.
func phpStreamTypeName(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case string:
		return "string"
	case bool:
		return "bool"
	case int, int64:
		return "int"
	case float64:
		return "float"
	}
	if runner.PhpxIsResource(v) {
		return "resource"
	}
	return "mixed"
}

// base64Params reads convert.base64-encode's line-length and line-break-chars,
// whose defaults are no wrapping and a newline.
func base64Params(params any) (int, string) {
	lineLen := 0
	lineEnd := "\n"
	options, ok := params.(*model.Array)
	if !ok {
		return lineLen, lineEnd
	}
	if v, ok := options.Get("line-length"); ok && v != nil {
		if n := phpval.Int(v); n > 0 {
			lineLen = int(n)
		}
	}
	if v, ok := options.Get("line-break-chars"); ok && v != nil {
		if text, ok := v.(string); ok && text != "" {
			lineEnd = text
		}
	}
	return lineLen, lineEnd
}

// registeredStreamFilters answers the names a script registered, in the order
// php's registry reports them.
func registeredStreamFilters(rt *runner.Runtime) []string {
	registry := filtersFor(rt)
	registry.Lock()
	defer registry.Unlock()
	return append([]string(nil), registry.names...)
}

// streamFilterError is what a filter answers when it reports PSFS_ERR_FATAL.
type streamFilterError struct{ message string }

func (e *streamFilterError) Error() string          { return e.message }
func (e *streamFilterError) ThrowableClass() string { return "Error" }
