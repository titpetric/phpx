//go:build phpx

package phpx

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPhpxPharArchiveRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.tar")
	archive := &pharArchive{local: path, filename: path}
	archive.put(&pharEntry{name: "nested/payload.txt", data: []byte("hello"), mode: 0644, modified: time.Now()})
	archive.put(&pharEntry{name: "plain.txt", data: []byte("plain"), mode: 0644, modified: time.Now()})
	archive.put(&pharEntry{name: "empty", dir: true, mode: 0755})
	if err := archive.save(); err != nil {
		t.Fatalf("save: %v", err)
	}
	reloaded := &pharArchive{local: path, filename: path}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if err := reloaded.load(data); err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(reloaded.entries) != 3 {
		t.Fatalf("entries = %d, want 3", len(reloaded.entries))
	}
	if got := string(reloaded.entries[0].data); got != "hello" {
		t.Errorf("first entry = %q, want hello", got)
	}
	if got := pharCleanName("../escape"); got != "" {
		t.Errorf("pharCleanName(../escape) = %q, want empty", got)
	}
	if got := pharCleanName("/a/./b/"); got != "a/b" {
		t.Errorf("pharCleanName(/a/./b/) = %q, want a/b", got)
	}
}

func TestPhpxPharGzipRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.tar.gz")
	archive := &pharArchive{local: path, filename: path, gzip: true}
	archive.put(&pharEntry{name: "top/a.txt", data: []byte("gz"), mode: 0644, modified: time.Now()})
	if err := archive.save(); err != nil {
		t.Fatalf("save: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	reloaded := &pharArchive{local: path, filename: path}
	if err := reloaded.load(data); err != nil {
		t.Fatalf("load: %v", err)
	}
	if !reloaded.gzip {
		t.Error("gzip flag not detected")
	}
	if len(reloaded.entries) != 1 || reloaded.entries[0].name != "top/a.txt" {
		t.Errorf("entries = %+v, want top/a.txt", reloaded.entries)
	}
}
