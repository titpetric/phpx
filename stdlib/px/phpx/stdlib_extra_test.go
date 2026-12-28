//go:build phpx

package phpx

import (
	"io"
	"testing"

	"github.com/titpetric/phpx/runner"
)

func TestStdlibExtraRegisters(t *testing.T) {
	rt := mustNew(t, io.Discard, runner.Options{})
	registerPhpxStdlibExtra(rt)
	for _, name := range []string{"readfile", "fpassthru", "fgetc", "stream_is_local", "iconv_strlen", "iconv_substr", "iconv_strpos", "iconv_strrpos", "parse_ini_file", "parse_ini_string", "hash_hkdf", "hash_pbkdf2"} {
		if _, ok := rt.LookupFunc(name); !ok {
			t.Errorf("%s is not registered", name)
		}
	}
}

func TestStdlibExtraIni(t *testing.T) {
	ini := "; comment\na = 1 ; trailing\n[one]\nb = yes\nc = off\nd[] = x\nd[] = y\n"
	arr := phpxParseIni(ini, true, 0)
	if v, _ := arr.Get("a"); v != "1" {
		t.Errorf("a = %v, want 1", v)
	}
	sec, _ := arr.Get("one")
	section, ok := sec.(interface{ Get(any) (any, bool) })
	if !ok {
		t.Fatalf("one is not an array: %T", sec)
	}
	if v, _ := section.Get("b"); v != "1" {
		t.Errorf("b = %v, want 1", v)
	}
	if v, _ := section.Get("c"); v != "" {
		t.Errorf("c = %v, want empty", v)
	}
}

func TestStdlibExtraDerivations(t *testing.T) {
	if _, ok := phpxHashFactory("sha256"); !ok {
		t.Fatal("sha256 is not a known digest")
	}
	if _, ok := phpxHashFactory("nope"); ok {
		t.Fatal("nope is a known digest")
	}
}
