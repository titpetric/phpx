//go:build phpx

package phpx

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/titpetric/phpx/runner"
)

// finfo.go binds php's fileinfo surface: finfo_open, the finfo class with
// file(), buffer() and set_flags(), finfo_file, finfo_buffer, finfo_set_flags
// and mime_content_type, over the FILEINFO_* flags. symfony/mime's guesser,
// which Laravel's UploadedFile::getMimeType() reaches, constructs a finfo with
// FILEINFO_MIME_TYPE and asks it for a path, so that path is the shape this
// binding has to answer.
//
// The type comes from Go's sniff over the first 512 bytes, plus the few
// signatures php's magic database knows and the sniff does not name, and the
// encoding follows php: us-ascii for a body of seven-bit bytes, utf-8 for valid
// UTF-8 text, binary for a format that is not text. php's database names more
// formats and gives a longer description; a type this binding does not
// recognise answers application/octet-stream, which is what php answers for one
// its database does not know either.

// FILEINFO_* is php's flag set.
const (
	phpxFileinfoNone         = 0
	phpxFileinfoSymlink      = 2
	phpxFileinfoDevices      = 8
	phpxFileinfoMimeType     = 16
	phpxFileinfoContinue     = 32
	phpxFileinfoPreserve     = 128
	phpxFileinfoRaw          = 256
	phpxFileinfoEncodingFlag = 1024
	phpxFileinfoMime         = 1040
	phpxFileinfoExtension    = 1 << 21
)

// finfo is php's handle: the flags and the runtime a warning goes to.
type finfo struct {
	rt    *runner.Runtime
	flags int64
}

func init() {
	runner.RegisterArea(`Runtime\PX\Fileinfo`, registerPhpxFileinfo)
}

// registerPhpxFileinfo installs the class, the functions and the constants.
func registerPhpxFileinfo(rt *runner.Runtime) {
	constructor := func(rest ...any) *finfo {
		return &finfo{rt: rt, flags: phpxFileinfoFlags(rest)}
	}
	rt.RegisterConstructor("finfo", constructor)
	rt.RegisterFunc("finfo_open", constructor)
	rt.RegisterFunc("finfo_close", func(*finfo) bool { return true })
	rt.RegisterFunc("finfo_file", func(f *finfo, filename string, rest ...any) any {
		return f.answerFile(filename, phpxFileinfoCallFlags(f, rest))
	})
	rt.RegisterFunc("finfo_buffer", func(f *finfo, data string, rest ...any) any {
		return phpxFileinfoAnswer([]byte(data), phpxFileinfoCallFlags(f, rest))
	})
	rt.RegisterFunc("finfo_set_flags", func(f *finfo, flags int64) bool {
		f.flags = flags
		return true
	})
	rt.RegisterFunc("mime_content_type", func(filename string) any {
		return (&finfo{rt: rt, flags: phpxFileinfoMimeType}).answerFile(filename, phpxFileinfoMimeType)
	})
	constants := map[string]int64{
		"FILEINFO_NONE":           phpxFileinfoNone,
		"FILEINFO_SYMLINK":        phpxFileinfoSymlink,
		"FILEINFO_DEVICES":        phpxFileinfoDevices,
		"FILEINFO_MIME_TYPE":      phpxFileinfoMimeType,
		"FILEINFO_CONTINUE":       phpxFileinfoContinue,
		"FILEINFO_PRESERVE_ATIME": phpxFileinfoPreserve,
		"FILEINFO_RAW":            phpxFileinfoRaw,
		"FILEINFO_MIME_ENCODING":  phpxFileinfoEncodingFlag,
		"FILEINFO_MIME":           phpxFileinfoMime,
		"FILEINFO_EXTENSION":      phpxFileinfoExtension,
	}
	for name, value := range constants {
		rt.SetConst(name, value)
	}
}

// phpxFileinfoFlags reads the flags argument of a constructor or finfo_open.
func phpxFileinfoFlags(args []any) int64 {
	if len(args) == 0 {
		return phpxFileinfoNone
	}
	return phpxFileinfoInt(args[0])
}

// phpxFileinfoCallFlags answers the flags one call answers with: the call's own
// when it passes one, the object's otherwise, as php does.
func phpxFileinfoCallFlags(f *finfo, args []any) int64 {
	if len(args) == 0 {
		return f.flags
	}
	if flags := phpxFileinfoInt(args[0]); flags != phpxFileinfoNone {
		return flags
	}
	return f.flags
}

// phpxFileinfoInt reads an integral script value, answering zero for anything else.
func phpxFileinfoInt(value any) int64 {
	switch v := value.(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case float64:
		return int64(v)
	case bool:
		if v {
			return 1
		}
	}
	return 0
}

// File answers finfo::file(): the description of the file at filename under the
// flags, or false and php's warning when it cannot be read.
func (f *finfo) File(filename string, rest ...any) any {
	return f.answerFile(filename, phpxFileinfoCallFlags(f, rest))
}

// Buffer answers finfo::buffer(): the description of data under the flags.
func (f *finfo) Buffer(data string, rest ...any) any {
	return phpxFileinfoAnswer([]byte(data), phpxFileinfoCallFlags(f, rest))
}

// SetFlags answers finfo::set_flags().
func (f *finfo) SetFlags(flags int64) bool {
	f.flags = flags
	return true
}

// answerFile reads filename whole and answers it under flags. A relative path
// resolves in the runtime's source filesystem first, as file_get_contents does,
// so a fixture finds the file beside it and a run finds the project's.
func (f *finfo) answerFile(filename string, flags int64) any {
	data, err := f.readFile(filename)
	if err != nil {
		if f.rt != nil {
			f.rt.PhpxWarning(2, "finfo_file("+filename+"): Failed to open stream: No such file or directory")
		}
		return false
	}
	return phpxFileinfoAnswer(data, flags)
}

// readFile answers the bytes at filename: the runtime's filesystem first, the
// host's second.
func (f *finfo) readFile(filename string) ([]byte, error) {
	if f.rt != nil {
		if source := f.rt.FS(); source != nil {
			if name := f.rt.ResolvePath(filename); name != "" {
				if data, err := fs.ReadFile(source, name); err == nil {
					return data, nil
				}
			}
		}
	}
	return os.ReadFile(filename)
}

// phpxFileinfoAnswer renders one body under flags.
func phpxFileinfoAnswer(data []byte, flags int64) any {
	mime, encoding, description := phpxDescribe(data)
	switch {
	case flags&phpxFileinfoMime == phpxFileinfoMime:
		return mime + "; charset=" + encoding
	case flags&phpxFileinfoMimeType == phpxFileinfoMimeType:
		return mime
	case flags&phpxFileinfoEncodingFlag == phpxFileinfoEncodingFlag:
		return encoding
	}
	return description
}

// phpxDescribe answers a body's type, encoding and description.
func phpxDescribe(data []byte) (mime, encoding, description string) {
	if len(data) == 0 {
		return "application/x-empty", "binary", "empty"
	}
	sniffed := http.DetectContentType(data)
	switch {
	case bytes.HasPrefix(data, []byte("<?php")):
		mime = "text/x-php"
	case strings.HasPrefix(sniffed, "image/png"):
		mime, description = "image/png", phpxPNGDescription(data)
	case bytes.HasPrefix(data, []byte("\xff\xd8\xff")):
		mime, description = "image/jpeg", "JPEG image data"
	case strings.HasPrefix(sniffed, "image/"):
		mime = strings.Fields(sniffed)[0]
		description = "image data"
	case strings.HasPrefix(sniffed, "application/pdf"):
		mime, description = "application/pdf", phpxPDFDescription(data)
	case strings.HasPrefix(sniffed, "application/zip"):
		mime, description = "application/zip", "Zip archive data"
	case strings.HasPrefix(sniffed, "text/"):
		mime = strings.TrimSuffix(strings.Fields(sniffed)[0], ";")
	default:
		return "application/octet-stream", "binary", "data"
	}
	encoding = phpxFileinfoEncoding(data, mime)
	if description == "" {
		switch {
		case mime == "text/plain" && encoding == "us-ascii":
			description = "ASCII text"
		case mime == "text/plain" && encoding == "utf-8":
			description = "Unicode text, UTF-8 text"
		case mime == "text/x-php" && encoding == "us-ascii":
			description = "PHP script, ASCII text"
		case mime == "text/x-php" && encoding == "utf-8":
			description = "PHP script, UTF-8 Unicode text"
		case mime == "text/html" && encoding == "us-ascii":
			description = "HTML document, ASCII text"
		case mime == "text/html" && encoding == "utf-8":
			description = "HTML document, Unicode text, UTF-8 text"
		default:
			description = "data"
		}
	}
	if strings.Contains(description, "text") && !bytes.ContainsRune(data, '\n') {
		description += ", with no line terminators"
	}
	return mime, encoding, description
}

// phpxFileinfoEncoding answers php's charset name for a body of the given type.
func phpxFileinfoEncoding(data []byte, mime string) string {
	if strings.HasPrefix(mime, "image/") || strings.HasPrefix(mime, "application/zip") {
		return "binary"
	}
	ascii := true
	for _, b := range data {
		if b >= 0x80 {
			ascii = false
			break
		}
	}
	switch {
	case ascii:
		return "us-ascii"
	case bytes.IndexByte(data, 0) >= 0:
		return "binary"
	case utf8.Valid(data):
		return "utf-8"
	}
	return "iso-8859-1"
}

// phpxPDFDescription names the PDF version the header carries.
func phpxPDFDescription(data []byte) string {
	header := string(data)
	if i := strings.IndexByte(header, '\n'); i >= 0 {
		header = header[:i]
	}
	version := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(header), "%PDF-"))
	if _, err := strconv.ParseFloat(version, 64); err == nil {
		return "PDF document, version " + version
	}
	return "PDF document"
}

// phpxPNGDescription reads IHDR for the dimensions, depth, colour and interlace
// php prints in its description.
func phpxPNGDescription(data []byte) string {
	const ihdr = 8 + 8
	if len(data) < ihdr+13 || string(data[12:16]) != "IHDR" {
		return "PNG image data"
	}
	width := binary.BigEndian.Uint32(data[16:20])
	height := binary.BigEndian.Uint32(data[20:24])
	depth, color, interlace := data[24], data[25], data[28]
	colors := map[byte]string{
		0: "grayscale", 2: "RGB", 3: "colormap", 4: "grayscale+alpha", 6: "RGBA",
	}[color]
	if colors == "" {
		colors = "unknown"
	}
	interlaced := "non-interlaced"
	if interlace != 0 {
		interlaced = "interlaced"
	}
	return fmt.Sprintf("PNG image data, %d x %d, %d-bit/color %s, %s", width, height, depth, colors, interlaced)
}
