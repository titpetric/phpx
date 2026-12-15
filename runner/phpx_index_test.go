package runner

import (
	"io"
	"testing"

	"github.com/titpetric/phpx/model"
)

// TestPhpxIndexWarn pins the warning and the message each base shape gets.
func TestPhpxIndexWarn(t *testing.T) {
	rt, err := New(io.Discard, Options{})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	rt.PhpxSetWarningSink(func(_ int64, message, _ string, _ int) {
		got = append(got, message)
	})

	array := model.NewArray()
	rt.phpxIndexWarn(array, "k")
	rt.phpxIndexWarn(array, int64(5))
	rt.phpxIndexWarn("abc", int64(10))
	rt.phpxIndexWarn(nil, "k")

	want := []string{
		`Undefined array key "k"`,
		"Undefined array key 5",
		"Uninitialized string offset 10",
		"Trying to access array offset on null",
	}
	if len(got) != len(want) {
		t.Fatalf("warnings = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("warning %d = %q, want %q", i, got[i], want[i])
		}
	}
}
