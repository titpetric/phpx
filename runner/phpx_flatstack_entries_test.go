package runner

import (
	"testing"
)

type testHostIter struct {
	keys, vals []any
	pos        int
}

func (t *testHostIter) Rewind() error         { t.pos = 0; return nil }
func (t *testHostIter) Valid() (bool, error)  { return t.pos < len(t.keys), nil }
func (t *testHostIter) Current() (any, error) { return t.vals[t.pos], nil }
func (t *testHostIter) Key() (any, error)     { return t.keys[t.pos], nil }
func (t *testHostIter) Next() error           { t.pos++; return nil }

func TestPhpxHostEntriesWalksIterator(t *testing.T) {
	it := &testHostIter{keys: []any{int64(0), int64(1)}, vals: []any{"a", "b"}}
	entries, ok := phpxHostEntries(it)
	if !ok || len(entries) != 2 || entries[0].Value != "a" || entries[1].Key != int64(1) {
		t.Fatalf("phpxHostEntries = %v, %v", entries, ok)
	}
	if _, ok := phpxHostEntries("plain"); ok {
		t.Error("a string is not a host iterator")
	}
}
