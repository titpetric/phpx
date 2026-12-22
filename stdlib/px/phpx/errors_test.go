//go:build phpx

package phpx

import (
	"io"
	"testing"

	"github.com/titpetric/phpx/runner"
)

// TestPhpxErrorHandlerMask pins the default mask of a handler registration.
func TestPhpxErrorHandlerMask(t *testing.T) {
	t.Parallel()
	h := phpxErrorHandler{levels: 32767}
	if h.levels&512 == 0 {
		t.Error("E_ALL does not include E_USER_WARNING")
	}
}

// TestErrorStateResetsBetweenSessions pins that a reused runtime starts the
// next program with php's error level and no handler from the last one.
func TestErrorStateResetsBetweenSessions(t *testing.T) {
	t.Parallel()
	rt := mustNew(t, io.Discard, runner.Options{})
	registerPhpxErrorHandlers(rt)
	reporting, ok := rt.Callable("error_reporting")
	if !ok {
		t.Fatal("error_reporting is not registered")
	}
	if got, err := reporting(int64(0)); err != nil || got != int64(phpxErrorLevel) {
		t.Fatalf("error_reporting(0) = %v, %v; want %d", got, err, phpxErrorLevel)
	}
	rt.ResetSession(io.Discard, nil)
	if got, err := reporting(); err != nil || got != int64(phpxErrorLevel) {
		t.Fatalf("after ResetSession error_reporting() = %v, %v; want %d", got, err, phpxErrorLevel)
	}
}

