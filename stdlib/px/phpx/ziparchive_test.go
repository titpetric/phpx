//go:build phpx

package phpx

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"

	"github.com/titpetric/phpx/model"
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

func TestPhpxZipArchiveWrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "write.zip")
	source := filepath.Join(dir, "source.txt")
	if err := os.WriteFile(source, []byte("source bytes"), 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}
	archive := &ZipArchive{}
	if got := archive.Open(path, int64(zipFlagCreate|zipFlagOverwrite)); got != true {
		t.Fatalf("Open(create) = %v, want true", got)
	}
	if archive.Filename != filepath.ToSlash(path) {
		t.Errorf("Filename = %q, want %q", archive.Filename, path)
	}
	if !archive.AddFromString("a.txt", "hello") {
		t.Fatal("AddFromString(a) = false")
	}
	big := strings.Repeat("abcdefghij", 1000)
	if !archive.AddFromString("big.txt", big) {
		t.Fatal("AddFromString(big) = false")
	}
	if !archive.AddEmptyDir("empty") {
		t.Fatal("AddEmptyDir(empty) = false")
	}
	if !archive.AddFile(source, "src/copy.txt") {
		t.Fatal("AddFile = false")
	}
	if !archive.SetCompressionName("big.txt", zipMethodDefault) {
		t.Fatal("SetCompressionName(big) = false")
	}
	if archive.SetCompressionName("missing.txt", zipMethodStore) {
		t.Error("SetCompressionName(missing) = true, want false")
	}
	if got := archive.LocateName("empty/"); got != int64(2) {
		t.Errorf("LocateName(empty/) = %v, want 2", got)
	}
	if archive.NumFiles != 4 {
		t.Errorf("NumFiles = %d, want 4", archive.NumFiles)
	}
	if got := archive.Close(); got != true {
		t.Fatalf("Close() = %v, want true", got)
	}

	reader := &ZipArchive{}
	if got := reader.Open(path); got != true {
		t.Fatalf("Open(read) = %v, want true", got)
	}
	if reader.NumFiles != 4 {
		t.Fatalf("NumFiles = %d, want 4", reader.NumFiles)
	}
	if got := reader.GetFromName("a.txt"); got != "hello" {
		t.Errorf("GetFromName(a) = %v, want hello", got)
	}
	if got := reader.GetFromName("src/copy.txt"); got != "source bytes" {
		t.Errorf("GetFromName(copy) = %v, want source bytes", got)
	}
	stat, ok := reader.StatName("big.txt").(*model.Array)
	if !ok {
		t.Fatalf("StatName(big) = %T, want an array", reader.StatName("big.txt"))
	}
	if method, _ := stat.Get("comp_method"); method != int64(zipMethodDeflate) {
		t.Errorf("big.txt comp_method = %v, want %d", method, zipMethodDeflate)
	}
	if !reader.RenameName("a.txt", "renamed.txt") {
		t.Error("RenameName = false")
	}
	if reader.RenameName("big.txt", "renamed.txt") {
		t.Error("RenameName onto existing = true, want false")
	}
	if !reader.DeleteName("empty/") || reader.DeleteName("empty/") {
		t.Error("DeleteName(empty/) did not answer true then false")
	}
	if !reader.Close() {
		t.Fatal("Close(reader) = false")
	}

	final := &ZipArchive{}
	if got := final.Open(path); got != true {
		t.Fatalf("Open(final) = %v, want true", got)
	}
	if final.NumFiles != 3 {
		t.Errorf("final NumFiles = %d, want 3", final.NumFiles)
	}
	if got := final.GetFromName("renamed.txt"); got != "hello" {
		t.Errorf("GetFromName(renamed) = %v, want hello", got)
	}
	if final.LocateName("empty/") != false {
		t.Errorf("LocateName(empty/) = %v, want false", final.LocateName("empty/"))
	}
	if got := big; final.GetFromName("big.txt") != got {
		t.Error("GetFromName(big) did not return the added content")
	}
	final.Close()

	if got := final.Open(path, int64(zipFlagCreate|zipFlagExcl)); got != int64(10) {
		t.Errorf("Open(EXCL) = %v, want ER_EXISTS 10", got)
	}
	if got := final.Open(path + ".missing"); got != int64(9) {
		t.Errorf("Open(missing) = %v, want ER_NOENT 9", got)
	}
}
