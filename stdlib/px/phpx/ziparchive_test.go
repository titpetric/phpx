//go:build phpx

package phpx

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPhpxZipMTime(t *testing.T) {
	if got := zipMTime(time.Time{}); got != 0 {
		t.Errorf("zipMTime(zero) = %d, want 0", got)
	}
	moment := time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)
	if got := zipMTime(moment); got != moment.In(time.Local).Unix() {
		t.Errorf("zipMTime() = %d, want the local reading php answers", got)
	}
}

func TestPhpxZipArchiveRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fixture.zip")
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	writer := zip.NewWriter(file)
	entry, err := writer.Create("greeting.txt")
	if err != nil {
		t.Fatalf("create entry: %v", err)
	}
	if _, err := entry.Write([]byte("hello zip")); err != nil {
		t.Fatalf("write entry: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	file.Close()

	archive := &ZipArchive{}
	if got := archive.Open(path); got != true {
		t.Fatalf("Open() = %v, want true", got)
	}
	if archive.NumFiles != 1 {
		t.Errorf("NumFiles = %d, want 1", archive.NumFiles)
	}
	if got := archive.LocateName("greeting.txt"); got != int64(0) {
		t.Errorf("LocateName() = %v, want 0", got)
	}
	if got := archive.LocateName("missing.txt"); got != false {
		t.Errorf("LocateName(missing) = %v, want false", got)
	}
	if got := archive.GetFromName("greeting.txt"); got != "hello zip" {
		t.Errorf("GetFromName() = %v, want the entry text", got)
	}
	if got, ok := archive.StatIndex(0).(interface{ Len() int }); !ok || got.Len() != 8 {
		t.Errorf("StatIndex() = %v, want php's eight keys", archive.StatIndex(0))
	}
	archive.Close()

	if got := archive.Open(path + ".missing"); got != int64(9) {
		t.Errorf("Open(missing) = %v, want ER_NOENT 9", got)
	}
	plain := filepath.Join(t.TempDir(), "plain.txt")
	if err := os.WriteFile(plain, []byte("not a zip"), 0o644); err != nil {
		t.Fatalf("write plain: %v", err)
	}
	if got := archive.Open(plain); got != int64(19) {
		t.Errorf("Open(non-zip) = %v, want ER_NOZIP 19", got)
	}
}
