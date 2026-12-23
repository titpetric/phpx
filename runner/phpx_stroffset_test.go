//go:build phpx

package runner

import (
	"io"
	"testing"

	"github.com/titpetric/phpx/model"
)

// TestPhpxArithTypeError pins the TypeError php raises for an operand
// arithmetic cannot convert, and the operand pairs it accepts.
func TestPhpxArithTypeError(t *testing.T) {
	t.Parallel()
	err := phpxArithTypeError("+", int64(1), "x")
	if err == nil || err.Error() != "Unsupported operand types: int + string" {
		t.Fatalf("int + string error = %v", err)
	}
	if err := phpxArithTypeError("-", 1.5, "x"); err == nil || err.Error() != "Unsupported operand types: float - string" {
		t.Errorf("float - string error = %v", err)
	}
	array, obj := model.NewArray(), &model.Object{Class: &model.Class{Name: "stdClass"}}
	if err := phpxArithTypeError("+", array, int64(1)); err == nil || err.Error() != "Unsupported operand types: array + int" {
		t.Errorf("array + int error = %v", err)
	}
	if err := phpxArithTypeError("*", int64(1), obj); err == nil || err.Error() != "Unsupported operand types: int * stdClass" {
		t.Errorf("int * stdClass error = %v", err)
	}
	for _, pair := range []struct{ a, b any }{
		{int64(1), "10"},
		{true, nil},
		{"2x", int64(3)},
	} {
		if err := phpxArithTypeError("+", pair.a, pair.b); err != nil {
			t.Errorf("accepted pair %v + %v = %v", pair.a, pair.b, err)
		}
	}
}

// TestPhpxStringOffsetAssign pins the conversion, warning and refusal rules
// of a string offset write.
func TestPhpxStringOffsetAssign(t *testing.T) {
	t.Parallel()
	rt, err := New(io.Discard, Options{})
	if err != nil {
		t.Fatal(err)
	}
	var warnings []string
	rt.PhpxSetWarningSink(func(_ int64, message, _ string, _ int) {
		warnings = append(warnings, message)
	})

	next, stored, err := rt.phpxStringOffsetAssign("abc", "01", "=", "XY")
	if err != nil || next != "aXc" || stored != "X" {
		t.Fatalf("write = %q, %v, %v", next, stored, err)
	}
	if len(warnings) != 1 || warnings[0] != "Only the first byte will be assigned to the string offset" {
		t.Errorf("warnings = %q", warnings)
	}
	warnings = nil

	next, stored, err = rt.phpxStringOffsetAssign("abc", int64(-4), "=", "Z")
	if err != nil || next != "abc" || stored != nil {
		t.Fatalf("negative write = %q, %v, %v", next, stored, err)
	}
	if len(warnings) != 1 || warnings[0] != "Illegal string offset -4" {
		t.Errorf("negative warnings = %q", warnings)
	}
	warnings = nil

	next, stored, err = rt.phpxStringOffsetAssign("ab", int64(4), "=", "Z")
	if err != nil || next != "ab  Z" || stored != "Z" {
		t.Fatalf("padded write = %q, %v, %v", next, stored, err)
	}

	_, _, err = rt.phpxStringOffsetAssign("abc", "x", "=", "Z")
	if err == nil || err.Error() != "Cannot access offset of type string on string" {
		t.Errorf("non-numeric key error = %v", err)
	}
	_, _, err = rt.phpxStringOffsetAssign("abc", int64(1), ".=", "Z")
	if err == nil || err.Error() != "Cannot use assign-op operators with string offsets" {
		t.Errorf("compound error = %v", err)
	}
	_, _, err = rt.phpxStringOffsetAssign("abc", int64(1), "=", "")
	if err == nil || err.Error() != "Cannot assign an empty string to a string offset" {
		t.Errorf("empty value error = %v", err)
	}

	_, err = rt.phpxStringOffsetKey(1.5)
	if err != nil {
		t.Errorf("float key = %v", err)
	}
	if len(warnings) != 1 || warnings[0] != "String offset cast occurred" {
		t.Errorf("casts = %q", warnings)
	}
	_, err = rt.phpxStringOffsetKey(model.NewArray())
	if err == nil || err.Error() != "Cannot access offset of type array on string" {
		t.Errorf("array key error = %v", err)
	}
}

// TestPhpxStringOffsetQuiet pins that isset() and ?? read a bad key without
// raising the TypeError a plain read does.
func TestPhpxStringOffsetQuiet(t *testing.T) {
	t.Parallel()
	rt, err := New(io.Discard, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.phpxIndexError("abc", "x"); err == nil {
		t.Fatal("plain read raised no TypeError")
	}
	rt.phpxQuietEnter(false)
	defer rt.phpxQuietLeave()
	if err := rt.phpxIndexError("abc", "x"); err != nil {
		t.Errorf("quiet read error = %v", err)
	}
}
