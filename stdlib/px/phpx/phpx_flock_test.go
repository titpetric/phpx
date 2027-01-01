//go:build phpx && !windows

package phpx

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPhpxFlockLocksAndUnlocks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hold.lock")
	first, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		t.Fatalf("open first: %v", err)
	}
	defer first.Close()
	second, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		t.Fatalf("open second: %v", err)
	}
	defer second.Close()
	if !phpxFlock(first, 2|4) {
		t.Fatal("first LOCK_EX|LOCK_NB failed")
	}
	if phpxFlock(second, 2|4) {
		t.Fatal("second LOCK_EX|LOCK_NB succeeded while held")
	}
	if !phpxFlock(first, 3) {
		t.Fatal("LOCK_UN failed")
	}
	if !phpxFlock(second, 2|4) {
		t.Fatal("second LOCK_EX|LOCK_NB failed after unlock")
	}
}
