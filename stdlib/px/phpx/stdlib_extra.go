//go:build phpx

package phpx

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"hash"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/titpetric/phpx/internal/phpval"
	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/runner"
)

func init() {
	runner.RegisterArea(`Runtime\PX\StdlibExtra`, registerPhpxStdlibExtra)
}

// registerPhpxStdlibExtra installs the php surfaces a framework's support code
// reaches and the core bindings left unbound: output of a file or a stream,
// single-character reads, stream locality, iconv's UTF-8 string helpers, INI
// parsing and the keyed hash derivations.
func registerPhpxStdlibExtra(rt *runner.Runtime) {
	registerStreamMeasures(rt)
	registerIconvHelpers(rt)
	registerIniParsers(rt)
	registerHashDerivations(rt)
}

// registerStreamMeasures installs readfile, fpassthru, fgetc and
// stream_is_local.
func registerStreamMeasures(rt *runner.Runtime) {
	// readfile writes every byte of $filename to the output and answers the
	// byte count, or false with php's warning when the file will not open.
	rt.RegisterFunc("readfile", func(name string) any {
		read, ok := rt.Callable("file_get_contents")
		if !ok {
			return false
		}
		res, err := read(name)
		if err != nil {
			return false
		}
		s, ok := res.(string)
		if !ok {
			return false
		}
		if _, err := io.WriteString(rt.Output(), s); err != nil {
			return false
		}
		return int64(len(s))
	})
	// fpassthru writes what is left of $stream to the output and answers the
	// bytes written, or false when the handle cannot be read.
	rt.RegisterFunc("fpassthru", func(stream any) any {
		reader, ok := stream.(io.Reader)
		if !ok || reader == nil {
			return false
		}
		n, err := io.Copy(rt.Output(), reader)
		if err != nil {
			return false
		}
		return n
	})
	// fgetc reads one byte from $stream and answers it, or false at the end
	// of the handle.
	rt.RegisterFunc("fgetc", func(stream any) any {
		reader, ok := stream.(io.Reader)
		if !ok || reader == nil {
			return false
		}
		var one [1]byte
		n, err := reader.Read(one[:])
		if n == 0 {
			_ = err
			return false
		}
		return string(one[:1])
	})
	// stream_is_local reports whether the name or resource names a local
	// stream: a plain path, file://, php:// or an unknown wrapper are local,
	// while http, ftp, data and friends are not.
	rt.RegisterFunc("stream_is_local", func(value any) bool {
		name, ok := value.(string)
		if !ok {
			return false
		}
		scheme, _, found := strings.Cut(name, "://")
		if !found {
			if colon := strings.IndexByte(name, ':'); colon > 0 {
				scheme = strings.ToLower(name[:colon])
				if isRemoteScheme(scheme) {
					return false
				}
			}
			return true
		}
		switch strings.ToLower(scheme) {
		case "php", "file":
			return true
		}
		return !isRemoteScheme(strings.ToLower(scheme))
	})
}

// isRemoteScheme names the stream wrappers php marks as remote.
func isRemoteScheme(scheme string) bool {
	switch scheme {
	case "http", "https", "ftp", "ftps", "sftp", "ssh2", "data", "phar", "zip", "compress.zlib", "compress.bzip2", "compress.zstd", "glob":
		return true
	}
	return false
}

// registerIconvHelpers installs iconv_strlen, iconv_substr, iconv_strpos and
// iconv_strrpos over UTF-8 character positions.
func registerIconvHelpers(rt *runner.Runtime) {
	rt.RegisterFunc("iconv_strlen", func(s string, _ ...any) int64 {
		return int64(utf8.RuneCountInString(s))
	})
	rt.RegisterFunc("iconv_substr", func(s string, start int64, rest ...any) any {
		runes := []rune(s)
		n := int64(len(runes))
		if start < 0 {
			start += n
			if start < 0 {
				start = 0
			}
		}
		if start > n {
			return ""
		}
		end := n
		if len(rest) > 0 && rest[0] != nil {
			length := phpval.Int(rest[0])
			if length < 0 {
				end = n + length
			} else {
				end = start + length
			}
		}
		if end < start {
			end = start
		}
		if end > n {
			end = n
		}
		return string(runes[start:end])
	})
	rt.RegisterFunc("iconv_strpos", func(s, needle string, remainder ...any) any {
		offset := int64(0)
		if len(remainder) > 0 {
			offset = phpval.Int(remainder[0])
		}
		runes := []rune(s)
		if offset < 0 {
			offset = 0
		}
		if offset > int64(len(runes)) {
			return false
		}
		pos := strings.Index(string(runes[offset:]), needle)
		if pos < 0 {
			return false
		}
		return offset + int64(utf8.RuneCountInString(string(runes[offset:])[:pos]))
	})
	rt.RegisterFunc("iconv_strrpos", func(s, needle string, remainder ...any) any {
		haystack := s
		offset := int64(0)
		if len(remainder) > 0 {
			offset = phpval.Int(remainder[0])
		}
		if offset > 0 {
			runes := []rune(haystack)
			if offset >= int64(len(runes)) {
				return false
			}
			haystack = string(runes[offset:])
		}
		pos := strings.LastIndex(haystack, needle)
		if pos < 0 {
			return false
		}
		return offset + int64(utf8.RuneCountInString(haystack[:pos]))
	})
}

// registerIniParsers installs parse_ini_file and parse_ini_string.
func registerIniParsers(rt *runner.Runtime) {
	parse := func(text string, processSections bool, scanner int64) any {
		return phpxParseIni(text, processSections, scanner)
	}
	rt.RegisterFunc("parse_ini_string", func(text string, rest ...any) any {
		processSections := false
		scanner := int64(0)
		if len(rest) > 0 && rest[0] != nil {
			processSections = phpval.Truthy(rest[0])
		}
		if len(rest) > 1 {
			scanner = phpval.Int(rest[1])
		}
		return parse(text, processSections, scanner)
	})
	rt.RegisterFunc("parse_ini_file", func(name string, rest ...any) any {
		processSections := false
		scanner := int64(0)
		if len(rest) > 0 && rest[0] != nil {
			processSections = phpval.Truthy(rest[0])
		}
		if len(rest) > 1 {
			scanner = phpval.Int(rest[1])
		}
		read, ok := rt.Callable("file_get_contents")
		if !ok {
			return false
		}
		res, err := read(name)
		if err != nil {
			return false
		}
		text, ok := res.(string)
		if !ok {
			return false
		}
		return parse(text, processSections, scanner)
	})
}

// phpxParseIni reads php's INI syntax: comments, quoted values, sections,
// appended arrays and the normal, raw and typed scanners.
func phpxParseIni(text string, processSections bool, scanner int64) *model.Array {
	root := model.NewArray()
	section := root
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, "\r")
		line = phpxIniStripComment(line)
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			name := strings.TrimSpace(line[1 : len(line)-1])
			if !processSections {
				section = root
				continue
			}
			existing, ok := root.Get(name)
			if ok {
				if arr, ok := existing.(*model.Array); ok {
					section = arr
					continue
				}
			}
			arr := model.NewArray()
			root.Set(name, arr)
			section = arr
			continue
		}
		key, raw, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		value := phpxIniValue(strings.TrimSpace(raw), scanner)
		phpxIniAssign(section, key, value, scanner)
	}
	return root
}

// phpxIniStripComment drops a ; or # comment that starts a line or follows
// whitespace outside a quoted value.
func phpxIniStripComment(line string) string {
	var quote byte
	for i := 0; i < len(line); i++ {
		c := line[i]
		if quote != 0 {
			if c == '\\' && quote == '"' && i+1 < len(line) {
				i++
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
			continue
		}
		if (c == ';' || c == '#') && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t') {
			return line[:i]
		}
	}
	return line
}

// phpxIniValue reads one INI value under the scanner's rules.
func phpxIniValue(raw string, scanner int64) any {
	quoted := false
	if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' {
		raw = phpxIniUnescape(raw[1 : len(raw)-1])
		quoted = true
	} else if len(raw) >= 2 && raw[0] == '\'' && raw[len(raw)-1] == '\'' && scanner != 1 {
		raw = raw[1 : len(raw)-1]
		quoted = true
	}
	if scanner == 2 {
		if quoted {
			return raw
		}
		lower := strings.ToLower(strings.TrimSpace(raw))
		switch lower {
		case "true", "on", "yes":
			return true
		case "false", "off", "no", "none", "null":
			return false
		}
		if n, err := parseInt64(raw); err == nil {
			return n
		}
		return raw
	}
	if scanner == 1 || quoted {
		return raw
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true", "on", "yes":
		return "1"
	case "false", "off", "no", "none", "null":
		return ""
	}
	return raw
}

// phpxIniUnescape expands the escapes php's double-quoted INI string holds.
func phpxIniUnescape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 >= len(s) {
			b.WriteByte(s[i])
			continue
		}
		i++
		switch s[i] {
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case '"':
			b.WriteByte('"')
		case '\\':
			b.WriteByte('\\')
		case '$':
			b.WriteByte('$')
		default:
			b.WriteByte('\\')
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func parseInt64(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

// phpxIniAssign stores key with its optional array suffix into section.
func phpxIniAssign(section *model.Array, key string, value any, _ int64) {
	key = strings.Trim(key, `"'`)
	base, bracket, has := strings.Cut(key, "[")
	if !has {
		section.Set(key, value)
		return
	}
	base = strings.TrimSpace(base)
	bracket = strings.TrimSuffix(bracket, "]")
	bracket = strings.Trim(bracket, `"'`)
	var arr *model.Array
	if existing, ok := section.Get(base); ok {
		if a, ok := existing.(*model.Array); ok {
			arr = a
		}
	}
	if arr == nil {
		arr = model.NewArray()
		section.Set(base, arr)
	}
	if bracket == "" {
		arr.Append(value)
		return
	}
	if n, err := parseInt64(bracket); err == nil {
		arr.Set(n, value)
	} else {
		arr.Set(bracket, value)
	}
}

// registerHashDerivations installs hash_hkdf and hash_pbkdf2 over the digest
// table.
func registerHashDerivations(rt *runner.Runtime) {
	rt.RegisterFunc("hash_hkdf", func(algo, key string, rest ...any) (string, error) {
		factory, ok := phpxHashFactory(algo)
		if !ok {
			return "", &valueError{message: "hash_hkdf(): Argument #1 ($algo) must be a valid hashing algorithm"}
		}
		length := int64(0)
		info := ""
		salt := ""
		if len(rest) > 0 && rest[0] != nil {
			length = phpval.Int(rest[0])
		}
		if len(rest) > 1 && rest[1] != nil {
			info = phpval.String(rest[1])
		}
		if len(rest) > 2 && rest[2] != nil {
			salt = phpval.String(rest[2])
		}
		hashLen := factory().Size()
		if length <= 0 {
			length = int64(hashLen)
		}
		if length > int64(255*hashLen) {
			return "", &valueError{message: "hash_hkdf(): Argument #3 ($length) is out of range"}
		}
		if salt == "" {
			salt = strings.Repeat("\x00", hashLen)
		}
		prk := phpxHMAC(factory, []byte(salt), []byte(key))
		var out []byte
		var prev []byte
		for i := byte(1); int64(len(out)) < length; i++ {
			mac := hmac.New(factory, prk)
			mac.Write(prev)
			mac.Write([]byte(info))
			mac.Write([]byte{i})
			prev = mac.Sum(nil)
			out = append(out, prev...)
		}
		return string(out[:length]), nil
	})
	rt.RegisterFunc("hash_pbkdf2", func(algo, password, salt string, iterations int64, rest ...any) (string, error) {
		factory, ok := phpxHashFactory(algo)
		if !ok {
			return "", &valueError{message: "hash_pbkdf2(): Argument #1 ($algo) must be a valid hashing algorithm"}
		}
		length := int64(0)
		binary := false
		if len(rest) > 0 && rest[0] != nil {
			length = phpval.Int(rest[0])
		}
		if len(rest) > 1 && rest[1] != nil {
			binary = phpval.Truthy(rest[1])
		}
		hashLen := int64(factory().Size())
		if length <= 0 {
			if binary {
				length = hashLen
			} else {
				length = 2 * hashLen
			}
		}
		if iterations < 1 {
			return "", &valueError{message: "hash_pbkdf2(): Argument #4 ($iterations) must be greater than 0"}
		}
		byteLen := length
		if !binary {
			byteLen = (length + 1) / 2
		}
		var out []byte
		for block := int64(1); int64(len(out)) < byteLen; block++ {
			buf := make([]byte, 4)
			buf[0] = byte(block >> 24)
			buf[1] = byte(block >> 16)
			buf[2] = byte(block >> 8)
			buf[3] = byte(block)
			mac := hmac.New(factory, []byte(password))
			mac.Write([]byte(salt))
			mac.Write(buf)
			u := mac.Sum(nil)
			t := make([]byte, len(u))
			copy(t, u)
			for i := int64(1); i < iterations; i++ {
				mac = hmac.New(factory, []byte(password))
				mac.Write(u)
				u = mac.Sum(nil)
				for j := range t {
					t[j] ^= u[j]
				}
			}
			out = append(out, t...)
		}
		out = out[:byteLen]
		if binary {
			return string(out[:length]), nil
		}
		return hex.EncodeToString(out)[:length], nil
	})
}

// phpxHashFactory maps php's algorithm names to the digest constructors the
// fork's hash bindings answer.
func phpxHashFactory(algo string) (func() hash.Hash, bool) {
	switch strings.ToLower(algo) {
	case "md5":
		return md5.New, true
	case "sha1":
		return sha1.New, true
	case "sha224":
		return sha256.New224, true
	case "sha256":
		return sha256.New, true
	case "sha384":
		return sha512.New384, true
	case "sha512":
		return sha512.New, true
	case "sha512/256":
		return sha512.New512_256, true
	case "sha512/224":
		return sha512.New512_224, true
	}
	return nil, false
}

// phpxHMAC answers the HMAC of data under key for one digest factory.
func phpxHMAC(factory func() hash.Hash, key, data []byte) []byte {
	mac := hmac.New(factory, key)
	mac.Write(data)
	return mac.Sum(nil)
}
