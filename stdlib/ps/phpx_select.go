//go:build phpx

package ps

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/titpetric/phpx/internal/phpval"
	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/runner"
	"golang.org/x/sys/unix"
)

// registerPhpxStreamSelect installs stream_select, the readiness wait a
// process driver runs over the pipes proc_open answers.
func registerPhpxStreamSelect(rt *runner.Runtime) {
	rt.RegisterFunc("stream_select", phpxStreamSelect)
}

// selectSet is one of the three arrays stream_select rewrites in place.
type selectSet struct {
	arg     *model.Array
	event   int16
	handles []any
	ready   []bool
	waits   []selectWait
}

// selectWait ties one polled descriptor to the handle it belongs to.
type selectWait struct {
	handle int
}

// phpxStreamSelect waits until a stream of the three sets is ready or the
// timeout passes, answers how many are ready, and rewrites each array to its
// ready handles, renumbered from zero as php renumbers them. A stream that is
// not a file answers ready: an in-memory reader has data and a writer takes it.
func phpxStreamSelect(read, write, except any, seconds any, micros ...any) (any, error) {
	timeout, err := phpxSelectTimeout(seconds, micros)
	if err != nil {
		return false, err
	}
	sets, err := phpxSelectSets(read, write, except)
	if err != nil {
		return false, err
	}
	poll := make([]unix.PollFd, 0, 8)
	for _, s := range sets {
		if s == nil {
			continue
		}
		s.collect(&poll)
	}
	if len(poll) > 0 {
		if _, err := unix.Poll(poll, timeout); err != nil {
			return false, nil
		}
		at := 0
		for _, s := range sets {
			if s == nil {
				continue
			}
			for _, w := range s.waits {
				fd := poll[at]
				at++
				if fd.Revents&int16(unix.POLLNVAL) != 0 {
					continue
				}
				if fd.Revents&(s.event|unix.POLLHUP|unix.POLLERR) != 0 {
					s.ready[w.handle] = true
				}
			}
		}
	}
	ready := 0
	for _, s := range sets {
		if s == nil {
			continue
		}
		ready += s.replay()
	}
	return int64(ready), nil
}

// phpxSelectSets reads the three arrays, answering a set with no array as a
// set of no handles; an argument that is neither is php's TypeError.
func phpxSelectSets(read, write, except any) ([]*selectSet, error) {
	sets := make([]*selectSet, 3)
	for i, arg := range []any{read, write, except} {
		if arg == nil {
			continue
		}
		a, ok := arg.(*model.Array)
		if !ok {
			name := []string{"$read", "$write", "$except"}[i]
			return nil, fmt.Errorf("stream_select(): Argument #%d (%s) must be of type ?array, %s given", i+1, name, phpTypeName(arg))
		}
		sets[i] = &selectSet{arg: a, event: []int16{unix.POLLIN, unix.POLLOUT, unix.POLLPRI}[i]}
	}
	return sets, nil
}

// collect records each handle of the set, queueing a descriptor for the ones
// that have one and marking the others ready.
func (s *selectSet) collect(poll *[]unix.PollFd) {
	if s.arg == nil {
		return
	}
	s.handles = make([]any, 0, s.arg.Len())
	s.ready = nil
	s.arg.Range(func(_, v any) bool {
		i := len(s.handles)
		s.handles = append(s.handles, v)
		s.ready = append(s.ready, false)
		if f, ok := v.(*os.File); ok && f != nil && f.Fd() != ^uintptr(0) {
			s.waits = append(s.waits, selectWait{handle: i})
			*poll = append(*poll, unix.PollFd{Fd: int32(f.Fd()), Events: s.event})
			return true
		}
		switch s.event {
		case unix.POLLIN:
			if _, ok := v.(io.Reader); ok {
				s.ready[i] = true
			}
		case unix.POLLOUT:
			if _, ok := v.(io.Writer); ok {
				s.ready[i] = true
			}
		}
		return true
	})
}

// replay rewrites the array to its ready handles and answers how many there are.
func (s *selectSet) replay() int {
	if s.arg == nil {
		return 0
	}
	ready := 0
	for _, r := range s.ready {
		if r {
			ready++
		}
	}
	if ready == 0 {
		s.arg.Clear()
		return 0
	}
	s.arg.Clear()
	for i, v := range s.handles {
		if s.ready[i] {
			s.arg.Append(v)
		}
	}
	return ready
}

// phpxSelectTimeout reads php's seconds and microseconds as a millisecond
// wait: a null seconds blocks until a stream is ready, and a negative value is
// php's ValueError.
func phpxSelectTimeout(seconds any, micros []any) (int, error) {
	if seconds == nil {
		return -1, nil
	}
	if !phpIntLike(seconds) {
		return 0, errors.New("stream_select(): Argument #4 ($seconds) must be of type ?int, " + phpTypeName(seconds) + " given")
	}
	sec := phpval.Int(seconds)
	if sec < 0 {
		return 0, errors.New("stream_select(): Argument #4 ($seconds) must be greater than or equal to 0")
	}
	ms := sec * 1000
	if len(micros) > 0 && micros[0] != nil {
		if !phpIntLike(micros[0]) {
			return 0, errors.New("stream_select(): Argument #5 ($microseconds) must be of type ?int, " + phpTypeName(micros[0]) + " given")
		}
		us := phpval.Int(micros[0])
		if us < 0 || us > 999999 {
			return 0, errors.New("stream_select(): Argument #5 ($microseconds) must be between 0 and 999999")
		}
		ms += (us + 999) / 1000
	}
	return int(ms), nil
}

// phpIntLike reports whether v is a value a call without strict_types
// coerces to an int: symfony/process passes Process::TIMEOUT_PRECISION * 1E6,
// a float, as $microseconds.
func phpIntLike(v any) bool {
	switch v.(type) {
	case int, int64, float64, bool, string:
		return true
	}
	return false
}

// phpTypeName is the type php names in a TypeError message.
func phpTypeName(v any) string {
	switch v.(type) {
	case string:
		return "string"
	case int64, int:
		return "int"
	case float64:
		return "float"
	case bool:
		return "bool"
	case *model.Array:
		return "array"
	}
	return "object"
}
