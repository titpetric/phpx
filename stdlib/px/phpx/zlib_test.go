//go:build phpx

package phpx

import (
	"testing"

	"github.com/titpetric/phpx/model"
)

func TestPhpxZlibOption(t *testing.T) {
	options := model.NewArray()
	options.Set("level", int64(9))
	if got := phpxZlibOption(options, "level", -1); got != 9 {
		t.Errorf("phpxZlibOption(level) = %d, want 9", got)
	}
	if got := phpxZlibOption(options, "window", 15); got != 15 {
		t.Errorf("phpxZlibOption(window) = %d, want the fallback 15", got)
	}
	if got := phpxZlibOption(nil, "level", -1); got != -1 {
		t.Errorf("phpxZlibOption(nil) = %d, want the fallback -1", got)
	}
	if got := phpxZlibOption(map[string]any{"level": 3}, "level", -1); got != 3 {
		t.Errorf("phpxZlibOption(map) = %d, want 3", got)
	}
}

func TestPhpxZlibMode(t *testing.T) {
	if got := phpxZlibMode(nil); got != 2 {
		t.Errorf("phpxZlibMode() = %d, want ZLIB_SYNC_FLUSH 2", got)
	}
	if got := phpxZlibMode([]any{int64(4)}); got != 4 {
		t.Errorf("phpxZlibMode(4) = %d, want 4", got)
	}
	if got := phpxZlibMode([]any{"x"}); got != 2 {
		t.Errorf("phpxZlibMode(string) = %d, want the fallback 2", got)
	}
}
