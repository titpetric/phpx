package runner

import (
	"bytes"
	"io"
	"testing"
)

// TestWarningSinkReceivesTheLevel pins what PhpxWarning hands the sink: the
// level, the message, and the site the statement has, which a bare runtime
// holds as an empty file and line 0.
func TestWarningSinkReceivesTheLevel(t *testing.T) {
	t.Parallel()
	rt, err := New(io.Discard, Options{})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	rt.PhpxSetWarningSink(func(level int64, message, file string, line int) {
		got = append(got, message)
		if level != 2 {
			t.Errorf("level = %d, want E_WARNING", level)
		}
		if file != "" || line != 0 {
			t.Errorf("site = %q:%d, want the empty site of a runtime that ran no statement", file, line)
		}
	})
	rt.PhpxWarning(2, "Undefined array key \"k\"")
	if len(got) != 1 || got[0] != `Undefined array key "k"` {
		t.Fatalf("sink = %q, want one warning", got)
	}
}

// TestErrorLevelAndWriter pins the level error_reporting reads back and the
// stream a printed warning goes to.
func TestErrorLevelAndWriter(t *testing.T) {
	t.Parallel()
	rt, err := New(io.Discard, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := rt.PhpxErrorLevel(); got != 0 {
		t.Errorf("a runtime installed no area holds level %d, want 0", got)
	}
	rt.PhpxSetErrorLevel(30719)
	if got := rt.PhpxErrorLevel(); got != 30719 {
		t.Errorf("level = %d, want E_ALL", got)
	}
	var out bytes.Buffer
	rt.PhpxSetErrorWriter(&out)
	if w := rt.PhpxErrorWriter(); w != &out {
		t.Error("the installed writer is not the one read back")
	}
}
