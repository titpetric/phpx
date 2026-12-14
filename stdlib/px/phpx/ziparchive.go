//go:build phpx

package phpx

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/runner"
)

// ziparchive.go is php's ZipArchive over Go's archive/zip. PhpSpreadsheet
// opens a ZIP two ways: its writer streams one through ZipStream, and its
// reader, and the writer's image path, open the same file with ZipArchive.
// The binding is read-only, and the writer never reaches it.
//
// The object answers php's errors as numbers: open() hands back true or one
// of the ER_* codes, where a call that takes an int answers -1 or false.

// ZipArchive is php's archive handle: one open ZIP, its entries, and the
// numFiles and name properties a caller reads.
type ZipArchive struct {
	rt *runner.Runtime
	// Name and NumFiles are php's public properties, read by reflection on
	// the host value.
	Name     string
	NumFiles int

	reader *zip.Reader
	closer io.Closer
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

// Open reads the archive at filename and answers true, or php's error code.
func (a *ZipArchive) Open(filename string, _ ...any) any {
	a.Close()
	reader, closer, err := a.openArchive(filename)
	if err != nil {
		switch {
		case errors.Is(err, os.ErrNotExist):
			return int64(9) // ER_NOENT
		case errors.Is(err, errNotZip):
			return int64(19) // ER_NOZIP
		default:
			return int64(11) // ER_OPEN
		}
	}
	a.reader, a.closer, a.Name, a.NumFiles = reader, closer, filename, len(reader.File)
	return true
}

func (a *ZipArchive) openArchive(filename string) (*zip.Reader, io.Closer, error) {
	file, err := os.Open(filepath.FromSlash(filename))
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

// Close releases the archive and clears the properties it set.
func (a *ZipArchive) Close() bool {
	if a.closer != nil {
		a.closer.Close()
		a.closer = nil
	}
	a.reader = nil
	a.NumFiles = 0
	return true
}

// GetFromName answers the bytes of the named entry, or false.
func (a *ZipArchive) GetFromName(name string, _ ...any) any {
	return readZipEntry(a.find(name))
}

// GetFromIndex answers the bytes of the entry at index, or false.
func (a *ZipArchive) GetFromIndex(index int64, _ ...any) any {
	entry, _ := a.at(index)
	return readZipEntry(entry)
}

// LocateName answers the index of the named entry, or false.
func (a *ZipArchive) LocateName(name string, _ ...any) any {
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
	entry, _ := a.at(index)
	if entry == nil {
		return false
	}
	return entry.Name
}

// StatName answers php's stat array for the named entry, or false.
func (a *ZipArchive) StatName(name string, _ ...any) any {
	entry := a.find(name)
	if entry == nil {
		return false
	}
	index, _ := a.LocateName(name).(int64)
	return zipStat(entry, index)
}

// StatIndex answers php's stat array for the entry at index, or false.
func (a *ZipArchive) StatIndex(index int64, _ ...any) any {
	entry, i := a.at(index)
	if entry == nil {
		return false
	}
	return zipStat(entry, i)
}

// Count answers Countable's count, php's numFiles.
func (a *ZipArchive) Count() int64 {
	if a.reader == nil {
		return 0
	}
	return int64(len(a.reader.File))
}

// GetArchiveComment answers the archive comment, which this binding never reads.
func (a *ZipArchive) GetArchiveComment(_ ...any) string { return "" }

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

func readZipEntry(entry *zip.File) any {
	if entry == nil {
		return false
	}
	reader, err := entry.Open()
	if err != nil {
		return false
	}
	defer reader.Close()
	data, err := io.ReadAll(reader)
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
