//go:build phpx

package phpx

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"errors"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/runner"
)

// ziparchive.go is php's ZipArchive over Go's archive/zip. PhpSpreadsheet
// opens a ZIP two ways: its writer streams one through ZipStream, and its
// reader, and the writer's image path, open the same file with ZipArchive.
// OpenSpout writes a workbook by adding the folder's files with addFile() and
// naming each entry's compression method before close(). The binding reads an
// archive and writes one, buffering the entries added to an open handle until
// close() writes the file.
//
// The object answers php's errors as numbers: open() hands back true or one
// of the ER_* codes, where a call that takes an int answers -1 or false.

const (
	zipFlagCreate    = 1
	zipFlagExcl      = 2
	zipFlagOverwrite = 8
	zipFlagRdonly    = 16

	zipMethodDefault = -1
	zipMethodStore   = 0
	zipMethodDeflate = 8
)

// ZipArchive is php's archive handle: one open ZIP, its entries, and the
// filename and numFiles properties a caller reads.
type ZipArchive struct {
	rt *runner.Runtime
	// Filename, NumFiles, LastID and Comment are php's public properties, read
	// by reflection on the host value.
	Filename string
	NumFiles int
	LastID   int
	Comment  string

	reader *zip.Reader
	closer io.Closer

	// path is the file open() names, the destination close() writes.
	path     string
	writable bool
	readOnly bool
	dirty    bool
	entries  []*zipEntry
}

// zipEntry is one buffered entry of an archive being written.
type zipEntry struct {
	name     string
	data     []byte
	method   int64
	isDir    bool
	modified time.Time
}

func registerZipArchive(rt *runner.Runtime) {
	rt.RegisterConstructor("ZipArchive", func() *ZipArchive { return &ZipArchive{rt: rt} })
	for name, value := range zipArchiveConsts {
		runner.PhpxRegisterHostConst("ZipArchive", name, value)
	}
}

var zipArchiveConsts = map[string]int64{
	"CREATE": 1, "EXCL": 2, "CHECKCONS": 4, "OVERWRITE": 8, "RDONLY": 16,
	"FL_NOCASE": 1, "FL_NODIR": 2, "FL_COMPRESSED": 4, "FL_UNCHANGED": 8,
	"CM_DEFAULT": -1, "CM_STORE": 0, "CM_SHRINK": 1, "CM_REDUCE_1": 2, "CM_REDUCE_2": 3,
	"CM_REDUCE_3": 4, "CM_REDUCE_4": 5, "CM_IMPLODE": 6, "CM_DEFLATE": 8,
	"CM_DEFLATE64": 9, "CM_PKWARE_IMPLODE": 10, "CM_BZIP2": 12, "CM_LZMA": 14,
	"CM_ZSTD": 93, "CM_XZ": 95,
	"EM_NONE": 0, "EM_AES_128": 1, "EM_AES_192": 2, "EM_AES_256": 3,
	"ER_OK": 0, "ER_MULTIDISK": 1, "ER_RENAME": 2, "ER_CLOSE": 3, "ER_SEEK": 4,
	"ER_READ": 5, "ER_WRITE": 6, "ER_CRC": 7, "ER_ZIPCLOSED": 8, "ER_NOENT": 9,
	"ER_EXISTS": 10, "ER_OPEN": 11, "ER_TMPOPEN": 12, "ER_ZLIB": 13,
	"ER_MEMORY": 14, "ER_CHANGED": 15, "ER_COMPNOTSUPP": 16, "ER_EOF": 17,
	"ER_INVAL": 18, "ER_NOZIP": 19, "ER_INTERNAL": 20, "ER_INCONS": 21,
	"ER_REMOVE": 22, "ER_DELETED": 23, "ER_ENCRNOTSUPP": 24, "ER_RDONLY": 25,
	"ER_NOPASSWD": 26, "ER_WRONGPASSWD": 27, "ER_OPNOTSUPP": 28, "ER_INUSE": 29,
	"ER_TELL": 30, "ER_COMPRESSED_DATA": 31, "ER_CANCELLED": 32,
}

func init() {
	runner.RegisterArea(`Runtime\PX\ZipArchive`, registerZipArchive)
}

var errNotZip = errors.New("not a zip archive")

func zipIntArg(value any) (int64, bool) {
	switch v := value.(type) {
	case int64:
		return v, true
	case int:
		return int64(v), true
	case float64:
		return int64(v), true
	}
	return 0, false
}

func zipErrorCode(err error) int64 {
	switch {
	case errors.Is(err, os.ErrNotExist):
		return 9 // ER_NOENT
	case errors.Is(err, errNotZip):
		return 19 // ER_NOZIP
	default:
		return 11 // ER_OPEN
	}
}

// Open opens or creates the archive at filename. The flags follow php:
// CREATE makes a missing file, OVERWRITE empties the archive, EXCL refuses an
// existing one and RDONLY keeps the handle for reading.
func (a *ZipArchive) Open(filename string, args ...any) any {
	a.Close()
	var flags int64
	if len(args) > 0 {
		if v, ok := zipIntArg(args[0]); ok {
			flags = v
		}
	}
	create := flags&zipFlagCreate != 0
	excl := flags&zipFlagExcl != 0
	overwrite := flags&zipFlagOverwrite != 0
	readOnly := flags&zipFlagRdonly != 0

	local := phpxHostPath(a.rt, filename)
	info, statErr := os.Stat(local)
	exists := statErr == nil && !info.IsDir()
	if exists && excl {
		return int64(10) // ER_EXISTS
	}
	a.path = local
	a.readOnly = readOnly
	switch {
	case create && overwrite:
		a.writable = !readOnly
		a.entries = []*zipEntry{}
		a.dirty = !readOnly
	case create && !exists:
		a.writable = !readOnly
		a.entries = []*zipEntry{}
		a.dirty = !readOnly
	case exists:
		reader, closer, err := a.openArchive(local, filename)
		if err != nil {
			a.path = ""
			return zipErrorCode(err)
		}
		a.reader, a.closer = reader, closer
		if create && !readOnly && !a.ensureWrite() {
			a.Close()
			return int64(11) // ER_OPEN
		}
	default:
		a.path = ""
		return int64(9) // ER_NOENT
	}
	resolved := filepath.ToSlash(local)
	if abs, err := filepath.Abs(local); err == nil {
		resolved = filepath.ToSlash(abs)
	}
	a.Filename = resolved
	if a.entries != nil {
		a.NumFiles = len(a.entries)
		a.LastID = len(a.entries) - 1
	} else if a.reader != nil {
		a.NumFiles = len(a.reader.File)
		a.LastID = len(a.reader.File) - 1
	}
	return true
}

func (a *ZipArchive) openArchive(local string, filename string) (*zip.Reader, io.Closer, error) {
	file, err := os.Open(local)
	if err == nil {
		info, statErr := file.Stat()
		if statErr != nil {
			file.Close()
			return nil, nil, statErr
		}
		reader, zipErr := zip.NewReader(file, info.Size())
		if zipErr != nil {
			file.Close()
			return nil, nil, errNotZip
		}
		return reader, file, nil
	}
	// A path the host resolves through its own filesystem rather than the
	// process working directory still opens, when it is a ZIP at all.
	if a.rt != nil && a.rt.FS() != nil {
		data, readErr := readFSFile(a.rt, filename)
		if readErr == nil {
			reader, zipErr := zip.NewReader(bytes.NewReader(data), int64(len(data)))
			if zipErr != nil {
				return nil, nil, errNotZip
			}
			return reader, nil, nil
		}
	}
	return nil, nil, err
}

// ensureWrite turns a read handle into buffered entries the write methods
// change, loading what the archive already held.
func (a *ZipArchive) ensureWrite() bool {
	if a.readOnly {
		return false
	}
	if a.writable {
		if a.entries == nil {
			a.entries = []*zipEntry{}
		}
		return true
	}
	if a.reader == nil {
		return false
	}
	entries := make([]*zipEntry, 0, len(a.reader.File))
	for _, file := range a.reader.File {
		data, err := zipFileData(file)
		if err != nil {
			return false
		}
		entries = append(entries, &zipEntry{
			name:     file.Name,
			data:     data,
			method:   int64(file.Method),
			isDir:    strings.HasSuffix(file.Name, "/"),
			modified: file.Modified,
		})
	}
	if a.closer != nil {
		a.closer.Close()
		a.closer = nil
	}
	a.reader = nil
	a.entries = entries
	a.writable = true
	return true
}

// Close writes the entries when the archive changed and releases the handle.
func (a *ZipArchive) Close() bool {
	if a.closer != nil {
		a.closer.Close()
		a.closer = nil
	}
	ok := true
	if a.writable && a.dirty {
		if err := a.flush(); err != nil {
			ok = false
		}
	}
	a.reader = nil
	a.entries = nil
	a.path = ""
	a.writable = false
	a.readOnly = false
	a.dirty = false
	a.Filename = ""
	a.NumFiles = 0
	a.LastID = 0
	return ok
}

func (a *ZipArchive) flush() error {
	if a.path == "" {
		return errors.New("no archive path")
	}
	file, err := os.Create(a.path)
	if err != nil {
		return err
	}
	writer := zip.NewWriter(file)
	if a.Comment != "" {
		if err := writer.SetComment(a.Comment); err != nil {
			writer.Close()
			file.Close()
			return err
		}
	}
	for _, entry := range a.entries {
		header := &zip.FileHeader{Name: entry.name}
		if !entry.modified.IsZero() {
			header.Modified = entry.modified
		}
		switch {
		case entry.isDir || strings.HasSuffix(entry.name, "/"):
			header.Method = zip.Store
		case entry.method == zipMethodStore:
			header.Method = zip.Store
		case entry.method == zipMethodDeflate:
			header.Method = zip.Deflate
		default:
			if zipDeflatesSmaller(entry.data) {
				header.Method = zip.Deflate
			} else {
				header.Method = zip.Store
			}
		}
		part, err := writer.CreateHeader(header)
		if err != nil {
			writer.Close()
			file.Close()
			return err
		}
		if len(entry.data) > 0 {
			if _, err := part.Write(entry.data); err != nil {
				writer.Close()
				file.Close()
				return err
			}
		}
	}
	if err := writer.Close(); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

// zipDeflatesSmaller mirrors libzip's default: keep the entry stored when
// deflate does not make it smaller.
func zipDeflatesSmaller(data []byte) bool {
	if len(data) == 0 {
		return false
	}
	var buf bytes.Buffer
	writer, err := flate.NewWriter(&buf, flate.DefaultCompression)
	if err != nil {
		return true
	}
	if _, err := writer.Write(data); err != nil {
		return true
	}
	if err := writer.Close(); err != nil {
		return true
	}
	return buf.Len() < len(data)
}

// AddFromString adds or replaces the named entry with content.
func (a *ZipArchive) AddFromString(name string, content string) bool {
	if !a.ensureWrite() {
		return false
	}
	return a.putEntry(name, []byte(content), false, time.Now())
}

// AddEmptyDir adds an empty directory entry, ending with a slash as php does.
func (a *ZipArchive) AddEmptyDir(name string) bool {
	if !a.ensureWrite() || name == "" {
		return false
	}
	if !strings.HasSuffix(name, "/") {
		name += "/"
	}
	return a.putEntry(name, nil, true, time.Now())
}

// AddFile adds the file at filename under entryname, or under its own path.
func (a *ZipArchive) AddFile(filename string, args ...any) bool {
	name := filename
	if len(args) > 0 {
		if given, ok := args[0].(string); ok && given != "" {
			name = given
		}
	}
	if !a.ensureWrite() {
		return false
	}
	local := phpxHostPath(a.rt, filename)
	data, err := os.ReadFile(local)
	modified := time.Now()
	if err == nil {
		if info, statErr := os.Stat(local); statErr == nil {
			modified = info.ModTime()
		}
	} else if a.rt != nil && a.rt.FS() != nil {
		data, err = readFSFile(a.rt, filename)
	}
	if err != nil {
		return false
	}
	return a.putEntry(name, data, false, modified)
}

func (a *ZipArchive) putEntry(name string, data []byte, isDir bool, modified time.Time) bool {
	if name == "" {
		return false
	}
	if existing := a.entry(name); existing != nil {
		existing.data = data
		existing.isDir = isDir
		if !modified.IsZero() {
			existing.modified = modified
		}
		a.dirty = true
		return true
	}
	a.entries = append(a.entries, &zipEntry{
		name:     name,
		data:     data,
		method:   zipMethodDefault,
		isDir:    isDir,
		modified: modified,
	})
	a.NumFiles = len(a.entries)
	a.LastID = len(a.entries) - 1
	a.dirty = true
	return true
}

func zipMethodSupported(method int64) bool {
	return method == zipMethodDefault || method == zipMethodStore || method == zipMethodDeflate
}

// SetCompressionName sets the compression method of the named entry.
func (a *ZipArchive) SetCompressionName(name string, method int64) bool {
	if !zipMethodSupported(method) || !a.ensureWrite() {
		return false
	}
	entry := a.entry(name)
	if entry == nil {
		return false
	}
	entry.method = method
	a.dirty = true
	return true
}

// SetCompressionIndex sets the compression method of the entry at index.
func (a *ZipArchive) SetCompressionIndex(index int64, method int64) bool {
	if !zipMethodSupported(method) || !a.ensureWrite() {
		return false
	}
	entry := a.entryAt(index)
	if entry == nil {
		return false
	}
	entry.method = method
	a.dirty = true
	return true
}

// DeleteName removes the named entry and answers whether it existed.
func (a *ZipArchive) DeleteName(name string) bool {
	if !a.ensureWrite() {
		return false
	}
	for i, entry := range a.entries {
		if entry.name == name {
			a.entries = append(a.entries[:i], a.entries[i+1:]...)
			a.NumFiles = len(a.entries)
			a.LastID = len(a.entries) - 1
			a.dirty = true
			return true
		}
	}
	return false
}

// DeleteIndex removes the entry at index and answers whether it existed.
func (a *ZipArchive) DeleteIndex(index int64) bool {
	if !a.ensureWrite() || index < 0 || index >= int64(len(a.entries)) {
		return false
	}
	a.entries = append(a.entries[:index], a.entries[index+1:]...)
	a.NumFiles = len(a.entries)
	a.LastID = len(a.entries) - 1
	a.dirty = true
	return true
}

// RenameName renames the named entry when the target name is free.
func (a *ZipArchive) RenameName(oldName string, newName string) bool {
	if !a.ensureWrite() || newName == "" {
		return false
	}
	entry := a.entry(oldName)
	if entry == nil {
		return false
	}
	if existing := a.entry(newName); existing != nil && existing != entry {
		return false
	}
	entry.name = newName
	a.dirty = true
	return true
}

// RenameIndex renames the entry at index when the target name is free.
func (a *ZipArchive) RenameIndex(index int64, newName string) bool {
	if !a.ensureWrite() || newName == "" {
		return false
	}
	entry := a.entryAt(index)
	if entry == nil {
		return false
	}
	if existing := a.entry(newName); existing != nil && existing != entry {
		return false
	}
	entry.name = newName
	a.dirty = true
	return true
}

// SetArchiveComment sets the archive comment written on close.
func (a *ZipArchive) SetArchiveComment(comment string) bool {
	a.Comment = comment
	if a.writable {
		a.dirty = true
	}
	return true
}

// UnchangeName, UnchangeIndex, UnchangeArchive and UnchangeAll are no-ops in
// this binding, which buffers edits rather than rolling them back.
func (a *ZipArchive) UnchangeName(_ string) bool { return true }
func (a *ZipArchive) UnchangeIndex(_ int64) bool { return true }
func (a *ZipArchive) UnchangeArchive() bool      { return true }
func (a *ZipArchive) UnchangeAll() bool          { return true }

// GetFromName answers the bytes of the named entry, or false.
func (a *ZipArchive) GetFromName(name string, _ ...any) any {
	if entry := a.entry(name); entry != nil {
		if entry.isDir {
			return ""
		}
		return string(entry.data)
	}
	if a.entries != nil {
		return false
	}
	return readZipEntry(a.find(name))
}

// GetFromIndex answers the bytes of the entry at index, or false.
func (a *ZipArchive) GetFromIndex(index int64, _ ...any) any {
	if entry := a.entryAt(index); entry != nil {
		if entry.isDir {
			return ""
		}
		if a.entries != nil {
			return string(entry.data)
		}
		file, _ := a.at(index)
		return readZipEntry(file)
	}
	file, _ := a.at(index)
	return readZipEntry(file)
}

// LocateName answers the index of the named entry, or false.
func (a *ZipArchive) LocateName(name string, _ ...any) any {
	for i, entry := range a.entries {
		if entry.name == name {
			return int64(i)
		}
	}
	if a.entries != nil {
		return false
	}
	if a.reader == nil {
		return false
	}
	for i, entry := range a.reader.File {
		if entry.Name == name {
			return int64(i)
		}
	}
	return false
}

// GetNameIndex answers the name at index, or false.
func (a *ZipArchive) GetNameIndex(index int64, _ ...any) any {
	if entry := a.entryAt(index); entry != nil {
		return entry.name
	}
	entry, _ := a.at(index)
	if entry == nil {
		return false
	}
	return entry.Name
}

// StatName answers php's stat array for the named entry, or false.
func (a *ZipArchive) StatName(name string, _ ...any) any {
	if a.entries != nil {
		for i, entry := range a.entries {
			if entry.name == name {
				return zipEntryStat(entry, int64(i))
			}
		}
		return false
	}
	entry := a.find(name)
	if entry == nil {
		return false
	}
	index, _ := a.LocateName(name).(int64)
	return zipStat(entry, index)
}

// StatIndex answers php's stat array for the entry at index, or false.
func (a *ZipArchive) StatIndex(index int64, _ ...any) any {
	if a.entries != nil {
		if entry := a.entryAt(index); entry != nil {
			return zipEntryStat(entry, index)
		}
		return false
	}
	entry, i := a.at(index)
	if entry == nil {
		return false
	}
	return zipStat(entry, i)
}

// Count answers Countable's count, php's numFiles.
func (a *ZipArchive) Count() int64 {
	if a.entries != nil {
		return int64(len(a.entries))
	}
	if a.reader == nil {
		return 0
	}
	return int64(len(a.reader.File))
}

// GetArchiveComment answers the archive comment.
func (a *ZipArchive) GetArchiveComment(_ ...any) string {
	if a.reader != nil {
		return a.reader.Comment
	}
	return a.Comment
}

func (a *ZipArchive) entry(name string) *zipEntry {
	for _, entry := range a.entries {
		if entry.name == name {
			return entry
		}
	}
	return nil
}

func (a *ZipArchive) entryAt(index int64) *zipEntry {
	if index < 0 || index >= int64(len(a.entries)) {
		return nil
	}
	return a.entries[index]
}

func (a *ZipArchive) find(name string) *zip.File {
	if a.reader == nil {
		return nil
	}
	for _, entry := range a.reader.File {
		if entry.Name == name {
			return entry
		}
	}
	return nil
}

func (a *ZipArchive) at(index int64) (*zip.File, int64) {
	if a.reader == nil || index < 0 || index >= int64(len(a.reader.File)) {
		return nil, 0
	}
	return a.reader.File[index], index
}

func zipEntryStat(entry *zipEntry, index int64) any {
	stat := model.NewArray()
	stat.Set("name", entry.name)
	stat.Set("index", index)
	stat.Set("crc", int64(crc32.ChecksumIEEE(entry.data)))
	stat.Set("size", int64(len(entry.data)))
	mtime := int64(0)
	if !entry.modified.IsZero() {
		mtime = entry.modified.In(time.Local).Unix()
	}
	stat.Set("mtime", mtime)
	stat.Set("comp_size", int64(len(entry.data)))
	method := entry.method
	if method < 0 || entry.isDir {
		method = 0
	}
	stat.Set("comp_method", method)
	stat.Set("encryption_method", int64(0))
	return stat
}

func zipStat(entry *zip.File, index int64) any {
	if entry == nil {
		return false
	}
	stat := model.NewArray()
	stat.Set("name", entry.Name)
	stat.Set("index", index)
	stat.Set("crc", int64(entry.CRC32))
	stat.Set("size", int64(entry.UncompressedSize64))
	stat.Set("mtime", zipMTime(entry.Modified))
	stat.Set("comp_size", int64(entry.CompressedSize64))
	stat.Set("comp_method", int64(entry.Method))
	stat.Set("encryption_method", int64(0))
	return stat
}

func zipMTime(modified time.Time) int64 {
	if modified.IsZero() {
		return 0
	}
	return modified.In(time.Local).Unix()
}

func zipFileData(entry *zip.File) ([]byte, error) {
	reader, err := entry.Open()
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	return io.ReadAll(reader)
}

func readZipEntry(entry *zip.File) any {
	if entry == nil {
		return false
	}
	data, err := zipFileData(entry)
	if err != nil {
		return false
	}
	return string(data)
}

// readFSFile reads filename through the runtime's source filesystem.
func readFSFile(rt *runner.Runtime, filename string) ([]byte, error) {
	file, err := rt.FS().Open(rt.ResolvePath(filename))
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(file)
}
