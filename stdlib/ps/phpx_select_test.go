//go:build phpx

package ps

import (
	"os"
	"testing"

	"github.com/titpetric/phpx/model"
)

// TestStreamSelectPollsPipes pins the readiness wait on an in-process pipe: a
// writable pipe answers ready, a read with no data answers 0 after the timeout
// and clears the array, and a byte written makes the read ready.
func TestStreamSelectPollsPipes(t *testing.T) {
	t.Parallel()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()

	read := model.NewArray()
	read.Append(r)
	write := model.NewArray()
	write.Append(w)
	except := model.NewArray()
	n, err := phpxStreamSelect(read, write, except, int64(0), int64(0))
	if err != nil || n != int64(1) || read.Len() != 0 || write.Len() != 1 {
		t.Fatalf("writable pipe = %v, %v, read %d write %d; want 1, nil, 0, 1", n, err, read.Len(), write.Len())
	}

	read = model.NewArray()
	read.Append(r)
	write = model.NewArray()
	n, err = phpxStreamSelect(read, write, except, int64(0), int64(100000))
	if err != nil || n != int64(0) || read.Len() != 0 {
		t.Fatalf("idle read = %v, %v, %d handles; want 0, nil, 0", n, err, read.Len())
	}

	if _, err := w.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
	read = model.NewArray()
	read.Append(r)
	n, err = phpxStreamSelect(read, nil, nil, int64(1))
	if err != nil || n != int64(1) || read.Len() != 1 {
		t.Fatalf("written read = %v, %v, %d handles; want 1, nil, 1", n, err, read.Len())
	}
}

// TestStreamSelectNullArrays pins php's null argument: a set with no array
// holds no handle and the call answers 0.
func TestStreamSelectNullArrays(t *testing.T) {
	t.Parallel()
	n, err := phpxStreamSelect(nil, nil, nil, int64(0))
	if err != nil || n != int64(0) {

		t.Fatalf("no arrays = %v, %v; want 0", n, err)
	}
}
