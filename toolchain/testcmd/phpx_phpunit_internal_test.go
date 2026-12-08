package testcmd

import (
	"os"
	"path/filepath"
	"testing"
)

// writeEntry lays down an executable-looking runner entry below dir.
func writeEntry(t *testing.T, dir, name string) string {
	t.Helper()
	entry := filepath.Join(dir, "vendor", "bin", name)
	if err := os.MkdirAll(filepath.Dir(entry), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(entry, []byte("<?php\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return entry
}

// TestVendoredSuitesFor covers which vendor trees count: a named directory,
// the working directory when the run names none, and a recursive root rather
// than the directories below it. phpunit wins over pest when a checkout ships
// both, and --json suppresses the run because it owns stdout.
func TestVendoredSuitesFor(t *testing.T) {
	t.Run("phpunit", func(t *testing.T) {
		dir := t.TempDir()
		entry := writeEntry(t, dir, "phpunit")
		suites := vendoredSuitesFor(Options{}, []string{dir})
		if len(suites) != 1 {
			t.Fatalf("suites = %+v, want one", suites)
		}
		if got := filepath.Join(suites[0].Dir, suites[0].Entry); got != entry {
			t.Fatalf("entry = %s, want %s", got, entry)
		}
	})

	t.Run("pest when phpunit is absent", func(t *testing.T) {
		dir := t.TempDir()
		writeEntry(t, dir, "pest")
		suites := vendoredSuitesFor(Options{}, []string{dir})
		if len(suites) != 1 || suites[0].Entry != filepath.Join("vendor", "bin", "pest") {
			t.Fatalf("suites = %+v, want the pest entry", suites)
		}
	})

	t.Run("no vendor tree", func(t *testing.T) {
		if suites := vendoredSuitesFor(Options{}, []string{t.TempDir()}); len(suites) != 0 {
			t.Fatalf("suites = %+v, want none", suites)
		}
	})

	t.Run("working directory", func(t *testing.T) {
		dir := t.TempDir()
		writeEntry(t, dir, "phpunit")
		t.Chdir(dir)
		if suites := vendoredSuitesFor(Options{}, nil); len(suites) != 1 {
			t.Fatalf("suites = %+v, want the working directory's entry", suites)
		}
	})

	t.Run("recursive root", func(t *testing.T) {
		dir := t.TempDir()
		writeEntry(t, dir, "phpunit")
		suites := vendoredSuitesFor(Options{}, []string{dir + "/..."})
		if len(suites) != 1 {
			t.Fatalf("suites = %+v, want the recursive root's entry", suites)
		}
	})

	t.Run("fixture path", func(t *testing.T) {
		dir := t.TempDir()
		writeEntry(t, dir, "phpunit")
		fixture := filepath.Join(dir, "name.phpt")
		if err := os.WriteFile(fixture, []byte("name: x\n---\n<?php\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if suites := vendoredSuitesFor(Options{}, []string{fixture}); len(suites) != 0 {
			t.Fatalf("suites = %+v, want none for a fixture path", suites)
		}
	})

	t.Run("json", func(t *testing.T) {
		dir := t.TempDir()
		writeEntry(t, dir, "phpunit")
		if suites := vendoredSuitesFor(Options{JSON: true}, []string{dir}); len(suites) != 0 {
			t.Fatalf("suites = %+v, want none under --json", suites)
		}
	})
}
