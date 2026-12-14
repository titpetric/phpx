//go:build phpx

package phpx

import "testing"

func TestPhpxFileinfoAnswer(t *testing.T) {
	f := &finfo{flags: phpxFileinfoMimeType}
	tests := []struct {
		name  string
		data  string
		flags int64
		want  string
	}{
		{"empty under MIME_TYPE", "", phpxFileinfoMimeType, "application/x-empty"},
		{"ascii text", "hello\n", phpxFileinfoMimeType, "text/plain"},
		{"ascii text under MIME", "hello\n", phpxFileinfoMime, "text/plain; charset=us-ascii"},
		{"ascii text under ENCODING", "hello\n", phpxFileinfoEncodingFlag, "us-ascii"},
		{"ascii text under NONE", "hello\n", phpxFileinfoNone, "ASCII text"},
		{"no terminator", "hello", phpxFileinfoNone, "ASCII text, with no line terminators"},
		{"utf-8 text", "héllo\n", phpxFileinfoEncodingFlag, "utf-8"},
		{"php source", "<?php echo 1;", phpxFileinfoMimeType, "text/x-php"},
		{"pdf", "%PDF-1.4\n", phpxFileinfoMimeType, "application/pdf"},
		{"unknown bytes", "\x00\x01\x02", phpxFileinfoMimeType, "application/octet-stream"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := phpxFileinfoAnswer([]byte(tt.data), tt.flags).(string)
			if got != tt.want {
				t.Errorf("phpxFileinfoAnswer(%q, %d) = %q, want %q", tt.data, tt.flags, got, tt.want)
			}
		})
	}
	// No flags on the call means the object's flags decide, and php's explicit
	// FILEINFO_NONE does the same rather than asking for the description.
	if got := phpxFileinfoAnswer([]byte("hello\n"), phpxFileinfoCallFlags(f, nil)); got != "text/plain" {
		t.Errorf("an argumentless call = %v, want the object's flags", got)
	}
	if got := phpxFileinfoAnswer([]byte("hello\n"), phpxFileinfoCallFlags(f, []any{int64(0)})); got != "text/plain" {
		t.Errorf("an explicit FILEINFO_NONE = %v, want the object's flags", got)
	}
}
