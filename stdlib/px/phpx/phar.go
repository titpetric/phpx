//go:build phpx

package phpx

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/runner"
)

// phar.go binds php's PharData: the tar, tar.gz and zip archive a script
// builds file by file, reads back through RecursiveIteratorIterator and
// unpacks with extractTo(). EpeSiCRM's migration cleanup archives the files
// it removes into a tar and verifies it by counting the iteration, and its
// Roundcube installer unpacks a release tar.gz into a staging directory.

func init() {
	runner.RegisterArea(`Runtime\PX\Phar`, registerPhar)
}

const pharSource = `<?php
class Phar {
    const NONE = 0;
    const GZ = 4096;
    const BZ2 = 8192;
    const PHAR = 1;
    const TAR = 2;
    const ZIP = 3;
    const COMPRESSED = 61440;
}
class PharException extends RuntimeException {}

class PharFileInfo extends SplFileInfo implements Stringable {
    public function __construct() {}
    public function getFilename(): string { return phpx_phar_entry($this, 'filename'); }
    public function getPathname(): string { return phpx_phar_entry($this, 'pathname'); }
    public function getPath(): string { return phpx_phar_entry($this, 'path'); }
    public function getExtension(): string { return pathinfo($this->getFilename(), PATHINFO_EXTENSION); }
    public function getBasename(string $suffix = ''): string {
        $name = $this->getFilename();
        return $suffix !== '' && str_ends_with($name, $suffix) ? substr($name, 0, -strlen($suffix)) : $name;
    }
    public function isFile(): bool { return phpx_phar_entry($this, 'dir') !== true; }
    public function isDir(): bool { return phpx_phar_entry($this, 'dir') === true; }
    public function getSize(): int { return phpx_phar_entry($this, 'size'); }
    public function getContent(): string { return phpx_phar_entry($this, 'content'); }
    public function getMTime(): int { return phpx_phar_entry($this, 'mtime'); }
    public function getPerms(): int { return phpx_phar_entry($this, 'perms'); }
    public function __toString(): string { return $this->getPathname(); }
}

class PharData extends Phar implements RecursiveIterator, SeekableIterator, ArrayAccess, Countable, Stringable {
    public function __construct(string $filename, int $flags = 0, ?string $alias = null, int $format = 0) {
        $error = phpx_phar_open($this, $filename, $flags, $format);
        if ($error !== '') {
            if (substr($error, 0, 8) === 'corrupt:') {
                throw new UnexpectedValueException(substr($error, 8));
            }
            throw new PharException($error);
        }
    }
    public function addFile(string $filename, ?string $localName = null): void {
        if (! phpx_phar_add_file($this, $filename, $localName)) {
            throw new RuntimeException('phar error: unable to open file "' . $filename . '" to add to phar archive');
        }
    }
    public function addFromString(string $localName, string $contents): void {
        if (! phpx_phar_add_string($this, $localName, $contents)) {
            throw new RuntimeException('phar error: unable to add "' . $localName . '" to phar archive');
        }
    }
    public function addEmptyDir(string $localName): void {
        if (! phpx_phar_add_dir($this, $localName)) {
            throw new RuntimeException('phar error: unable to add directory "' . $localName . '" to phar archive');
        }
    }
    public function extractTo(string $directory, $files = null, bool $overwrite = false): bool {
        if (! phpx_phar_extract($this, $directory, $files, $overwrite)) {
            throw new PharException('Extraction from phar "' . phpx_phar_path($this) . '" failed');
        }
        return true;
    }
    public function count(): int { return phpx_phar_count($this); }
    public function getPath(): string { return phpx_phar_path($this); }
    public function rewind(): void { phpx_phar_iter_rewind($this); }
    public function valid(): bool { return phpx_phar_iter_valid($this); }
    public function current(): mixed { return phpx_phar_iter_current($this); }
    public function key(): mixed { return phpx_phar_iter_key($this); }
    public function next(): void { phpx_phar_iter_next($this); }
    public function hasChildren(): bool { return phpx_phar_iter_has_children($this); }
    public function getChildren(): ?RecursiveIterator { return phpx_phar_iter_children($this); }
    public function seek(int $offset): void {
        if (! phpx_phar_iter_seek($this, $offset)) {
            throw new OutOfBoundsException('Seek position ' . $offset . ' is out of range');
        }
    }
    public function offsetExists($offset): bool { return phpx_phar_offset_exists($this, $offset); }
    public function offsetGet($offset): mixed {
        $entry = phpx_phar_offset_get($this, $offset);
        if ($entry === null) {
            throw new OutOfBoundsException('Entry ' . $offset . ' does not exist');
        }
        return $entry;
    }
    public function offsetSet($offset, $value): void {
        if (! phpx_phar_offset_set($this, $offset, $value)) {
            throw new RuntimeException('phar error: unable to write entry');
        }
    }
    public function offsetUnset($offset): void { phpx_phar_offset_unset($this, $offset); }
    public function __toString(): string { return phpx_phar_path($this); }
}
`

type pharEntry struct {
	name     string
	data     []byte
	dir      bool
	mode     int64
	modified time.Time
}

type pharArchive struct {
	rt       *runner.Runtime
	local    string
	filename string
	gzip     bool
	zip      bool
	entries  []*pharEntry
}

type pharNode struct {
	name  string
	dir   bool
	entry *pharEntry
}

type pharView struct {
	archive *pharArchive
	prefix  string
	nodes   []pharNode
	cursor  int
}

type pharFile struct {
	pathname string
	name     string
	dir      bool
	size     int64
	content  string
	mode     int64
	modified time.Time
}

func registerPhar(rt *runner.Runtime) {
	rt.RegisterClassSource("host:phar.php", pharSource, "Phar", "PharException", "PharFileInfo", "PharData")
	rt.RegisterFunc("phpx_phar_open", func(obj *model.Object, filename string, flags int64, format int64) string {
		return phpxPharOpen(rt, obj, filename, flags, format)
	})
	rt.RegisterFunc("phpx_phar_add_file", phpxPharAddFile)
	rt.RegisterFunc("phpx_phar_add_string", phpxPharAddString)
	rt.RegisterFunc("phpx_phar_add_dir", phpxPharAddDir)
	rt.RegisterFunc("phpx_phar_extract", phpxPharExtract)
	rt.RegisterFunc("phpx_phar_count", phpxPharCount)
	rt.RegisterFunc("phpx_phar_path", phpxPharPath)
	rt.RegisterFunc("phpx_phar_entry", phpxPharEntry)
	rt.RegisterFunc("phpx_phar_iter_rewind", phpxPharIterRewind)
	rt.RegisterFunc("phpx_phar_iter_valid", phpxPharIterValid)
	rt.RegisterFunc("phpx_phar_iter_current", func(obj *model.Object) any { return phpxPharIterCurrent(rt, obj) })
	rt.RegisterFunc("phpx_phar_iter_key", phpxPharIterKey)
	rt.RegisterFunc("phpx_phar_iter_next", phpxPharIterNext)
	rt.RegisterFunc("phpx_phar_iter_has_children", phpxPharIterHasChildren)
	rt.RegisterFunc("phpx_phar_iter_children", func(obj *model.Object) any { return phpxPharIterChildren(rt, obj) })
	rt.RegisterFunc("phpx_phar_iter_seek", phpxPharIterSeek)
	rt.RegisterFunc("phpx_phar_offset_exists", phpxPharOffsetExists)
	rt.RegisterFunc("phpx_phar_offset_get", func(obj *model.Object, offset any) any { return phpxPharOffsetGet(rt, obj, offset) })
	rt.RegisterFunc("phpx_phar_offset_set", phpxPharOffsetSet)
	rt.RegisterFunc("phpx_phar_offset_unset", phpxPharOffsetUnset)
}

func pharCleanName(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	name = strings.TrimLeft(name, "/")
	if name == "" {
		return ""
	}
	clean := path.Clean(name)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return ""
	}
	return clean
}

func pharViewOf(value any) *pharView {
	obj, ok := value.(*model.Object)
	if !ok || obj == nil {
		return nil
	}
	view, _ := obj.PhpxHost.(*pharView)
	if view == nil || view.archive == nil {
		return nil
	}
	return view
}

func pharFileOf(value any) *pharFile {
	obj, ok := value.(*model.Object)
	if !ok || obj == nil {
		return nil
	}
	file, _ := obj.PhpxHost.(*pharFile)
	return file
}

func phpxPharOpen(rt *runner.Runtime, obj *model.Object, filename string, flags int64, format int64) string {
	_ = flags
	_ = format
	local := phpxHostPath(rt, filename)
	abs := filename
	if p, err := filepath.Abs(local); err == nil {
		abs = filepath.ToSlash(p)
	}
	archive := &pharArchive{rt: rt, local: local, filename: abs}
	data, err := os.ReadFile(local)
	if err != nil && archive.rt != nil && archive.rt.FS() != nil {
		if d, readErr := readFSFile(archive.rt, filename); readErr == nil {
			data, err = d, nil
		}
	}
	switch {
	case err == nil:
		if loadErr := archive.load(data); loadErr != nil {
			return "corrupt:internal corruption of phar \"" + filename + "\" (" + loadErr.Error() + ")"
		}
	case errors.Is(err, os.ErrNotExist):
		lower := strings.ToLower(filename)
		archive.gzip = strings.HasSuffix(lower, ".gz") || strings.HasSuffix(lower, ".tgz")
	default:
		return err.Error()
	}
	obj.PhpxHost = &pharView{archive: archive}
	return ""
}

func (a *pharArchive) load(data []byte) error {
	fmt := a.formatOf(data)
	switch fmt {
	case "gzip":
		reader, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return err
		}
		plain, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			return err
		}
		a.gzip = true
		return a.loadTar(plain)
	case "zip":
		a.zip = true
		return a.loadZip(data)
	default:
		if err := a.loadTar(data); err != nil {
			return err
		}
		lower := strings.ToLower(a.filename)
		a.gzip = strings.HasSuffix(lower, ".gz") || strings.HasSuffix(lower, ".tgz")
		return nil
	}
}

func (a *pharArchive) formatOf(data []byte) string {
	if len(data) >= 2 && data[0] == 0x1f && data[1] == 0x8b {
		return "gzip"
	}
	if len(data) >= 4 && data[0] == 'P' && data[1] == 'K' && (data[2] == 3 || data[2] == 5) {
		return "zip"
	}
	return "tar"
}

func (a *pharArchive) loadTar(data []byte) error {
	reader := tar.NewReader(bytes.NewReader(data))
	for {
		header, err := reader.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name := pharCleanName(header.Name)
		if name == "" {
			continue
		}
		dir := header.Typeflag == tar.TypeDir || strings.HasSuffix(header.Name, "/")
		entry := &pharEntry{name: name, dir: dir, mode: header.Mode, modified: header.ModTime}
		if !dir {
			body, readErr := io.ReadAll(reader)
			if readErr != nil {
				return readErr
			}
			entry.data = body
		}
		a.put(entry)
	}
}

func (a *pharArchive) loadZip(data []byte) error {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	for _, file := range reader.File {
		name := pharCleanName(file.Name)
		if name == "" {
			continue
		}
		entry := &pharEntry{name: name, dir: file.FileInfo().IsDir(), mode: int64(file.Mode().Perm()), modified: file.Modified}
		if !entry.dir {
			part, openErr := file.Open()
			if openErr != nil {
				return openErr
			}
			body, readErr := io.ReadAll(part)
			part.Close()
			if readErr != nil {
				return readErr
			}
			entry.data = body
		}
		a.put(entry)
	}
	return nil
}

func (a *pharArchive) put(entry *pharEntry) {
	for i, existing := range a.entries {
		if existing.name == entry.name {
			a.entries[i] = entry
			return
		}
	}
	a.entries = append(a.entries, entry)
}

func (a *pharArchive) save() error {
	var out bytes.Buffer
	if a.zip {
		writer := zip.NewWriter(&out)
		for _, entry := range a.entries {
			header := &zip.FileHeader{Name: entry.name}
			if entry.dir {
				header.Name += "/"
				header.Method = zip.Store
			} else if entry.modified.IsZero() {
				header.Modified = time.Now()
			} else {
				header.Modified = entry.modified
			}
			part, err := writer.CreateHeader(header)
			if err != nil {
				writer.Close()
				return err
			}
			if !entry.dir {
				if _, err := part.Write(entry.data); err != nil {
					writer.Close()
					return err
				}
			}
		}
		if err := writer.Close(); err != nil {
			return err
		}
		return os.WriteFile(a.local, out.Bytes(), 0644)
	}
	var tarBuf bytes.Buffer
	writer := tar.NewWriter(&tarBuf)
	for _, entry := range a.entries {
		header := &tar.Header{Name: entry.name, Mode: entry.mode, ModTime: entry.modified, Size: int64(len(entry.data))}
		if entry.dir {
			header.Name += "/"
			header.Typeflag = tar.TypeDir
			header.Size = 0
			if header.Mode == 0 {
				header.Mode = 0755
			}
		} else {
			header.Typeflag = tar.TypeReg
			if header.Mode == 0 {
				header.Mode = 0644
			}
		}
		if err := writer.WriteHeader(header); err != nil {
			writer.Close()
			return err
		}
		if !entry.dir {
			if _, err := writer.Write(entry.data); err != nil {
				writer.Close()
				return err
			}
		}
	}
	if err := writer.Close(); err != nil {
		return err
	}
	if a.gzip {
		gz := gzip.NewWriter(&out)
		if _, err := gz.Write(tarBuf.Bytes()); err != nil {
			gz.Close()
			return err
		}
		if err := gz.Close(); err != nil {
			return err
		}
	} else {
		out = tarBuf
	}
	return os.WriteFile(a.local, out.Bytes(), 0644)
}

func phpxPharAddFile(obj *model.Object, filename string, localName any) bool {
	view := pharViewOf(obj)
	if view == nil || view.archive.rt == nil {
		return false
	}
	archive := view.archive
	local := phpxHostPath(archive.rt, filename)
	data, err := os.ReadFile(local)
	var info os.FileInfo
	if err == nil {
		info, _ = os.Stat(local)
	}
	if err != nil && archive.rt.FS() != nil {
		if d, readErr := readFSFile(archive.rt, filename); readErr == nil {
			data, err = d, nil
		}
	}
	if err != nil {
		return false
	}
	name, _ := localName.(string)
	if name == "" {
		name = path.Base(strings.ReplaceAll(filename, "\\", "/"))
	}
	name = pharCleanName(name)
	if name == "" {
		return false
	}
	entry := &pharEntry{name: name, data: data, mode: 0644, modified: time.Now()}
	if info != nil {
		entry.mode = int64(info.Mode().Perm())
		if entry.mode == 0 {
			entry.mode = 0644
		}
		entry.modified = info.ModTime()
	}
	archive.put(entry)
	return archive.save() == nil
}

func phpxPharAddString(obj *model.Object, localName string, contents string) bool {
	view := pharViewOf(obj)
	if view == nil {
		return false
	}
	name := pharCleanName(localName)
	if name == "" {
		return false
	}
	view.archive.put(&pharEntry{name: name, data: []byte(contents), mode: 0644, modified: time.Now()})
	return view.archive.save() == nil
}

func phpxPharAddDir(obj *model.Object, localName string) bool {
	view := pharViewOf(obj)
	if view == nil {
		return false
	}
	name := pharCleanName(localName)
	if name == "" {
		return false
	}
	view.archive.put(&pharEntry{name: name, dir: true, mode: 0755, modified: time.Now()})
	return view.archive.save() == nil
}

func pharExtractMatch(files any, name string) bool {
	switch filter := files.(type) {
	case nil:
		return true
	case string:
		if filter == "" {
			return true
		}
		prefix := strings.TrimSuffix(pharCleanName(filter), "/")
		if prefix == "" {
			return true
		}
		return name == prefix || strings.HasPrefix(name, prefix+"/")
	case *model.Array:
		matched := false
		filter.Range(func(_, value any) bool {
			if pharExtractMatch(value, name) {
				matched = true
				return false
			}
			return true
		})
		return matched
	}
	return true
}

func phpxPharExtract(obj *model.Object, directory string, files any, overwrite bool) bool {
	view := pharViewOf(obj)
	if view == nil {
		return false
	}
	archive := view.archive
	destRoot := phpxHostPath(archive.rt, directory)
	for _, entry := range archive.entries {
		if !pharExtractMatch(files, entry.name) {
			continue
		}
		dest := filepath.Join(destRoot, filepath.FromSlash(entry.name))
		cleanRoot := filepath.Clean(destRoot)
		cleanDest := filepath.Clean(dest)
		if cleanDest != cleanRoot && !strings.HasPrefix(cleanDest, cleanRoot+string(filepath.Separator)) {
			return false
		}
		if entry.dir {
			if err := os.MkdirAll(dest, 0755); err != nil {
				return false
			}
			continue
		}
		if _, err := os.Stat(dest); err == nil && !overwrite {
			return false
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return false
		}
		mode := os.FileMode(entry.mode & 0777)
		if mode == 0 {
			mode = 0644
		}
		if err := os.WriteFile(dest, entry.data, mode); err != nil {
			return false
		}
	}
	return true
}

func phpxPharCount(value any) int64 {
	view := pharViewOf(value)
	if view == nil {
		return 0
	}
	return int64(len(view.archive.entries))
}

func phpxPharPath(value any) string {
	view := pharViewOf(value)
	if view == nil {
		return ""
	}
	return view.archive.filename
}

func phpxPharEntry(value any, field string) any {
	file := pharFileOf(value)
	if file == nil {
		return nil
	}
	switch field {
	case "filename":
		return path.Base(file.name)
	case "pathname":
		return file.pathname
	case "path":
		return path.Dir(file.pathname)
	case "dir":
		return file.dir
	case "size":
		return file.size
	case "content":
		return file.content
	case "mtime":
		return file.modified.Unix()
	case "perms":
		return file.mode
	}
	return nil
}

func (v *pharView) rebuild() {
	v.nodes = v.nodes[:0]
	if v.archive == nil {
		return
	}
	index := map[string]int{}
	for _, entry := range v.archive.entries {
		name := entry.name
		if v.prefix != "" {
			if !strings.HasPrefix(name, v.prefix) {
				continue
			}
			name = strings.TrimPrefix(name, v.prefix)
		}
		if name == "" {
			continue
		}
		direct := name
		deeper := false
		if i := strings.IndexByte(name, '/'); i >= 0 {
			direct = name[:i]
			deeper = true
		}
		if direct == "" {
			continue
		}
		isDir := entry.dir || deeper
		if idx, ok := index[direct]; ok {
			if isDir && !v.nodes[idx].dir {
				v.nodes[idx].dir = true
				v.nodes[idx].entry = nil
			}
			continue
		}
		node := pharNode{name: direct, dir: isDir}
		if !isDir {
			node.entry = entry
		}
		index[direct] = len(v.nodes)
		v.nodes = append(v.nodes, node)
	}
	sort.SliceStable(v.nodes, func(i, j int) bool { return v.nodes[i].name < v.nodes[j].name })
}

func pharNewObject(rt *runner.Runtime, class string, host any) any {
	value, err := rt.PhpxNewWithoutConstructor(class)
	if err != nil {
		return nil
	}
	obj, ok := value.(*model.Object)
	if !ok {
		return nil
	}
	obj.PhpxHost = host
	return obj
}

func pharFileObject(rt *runner.Runtime, view *pharView, node *pharNode) any {
	pathname := "phar://" + view.archive.filename + "/" + view.prefix + node.name
	file := &pharFile{pathname: pathname, name: view.prefix + node.name, dir: node.dir}
	if node.entry != nil {
		file.size = int64(len(node.entry.data))
		file.content = string(node.entry.data)
		file.mode = node.entry.mode
		file.modified = node.entry.modified
	} else {
		file.mode = 0755
	}
	return pharNewObject(rt, "PharFileInfo", file)
}

func phpxPharIterRewind(value any) {
	view := pharViewOf(value)
	if view == nil {
		return
	}
	view.rebuild()
	view.cursor = 0
}

func phpxPharIterValid(value any) bool {
	view := pharViewOf(value)
	return view != nil && view.cursor < len(view.nodes)
}

func phpxPharIterNext(value any) {
	view := pharViewOf(value)
	if view != nil {
		view.cursor++
	}
}

func phpxPharIterHasChildren(value any) bool {
	view := pharViewOf(value)
	if view == nil || view.cursor >= len(view.nodes) {
		return false
	}
	node := view.nodes[view.cursor]
	return node.dir
}

func phpxPharIterKey(value any) any {
	view := pharViewOf(value)
	if view == nil || view.cursor >= len(view.nodes) {
		return nil
	}
	return "phar://" + view.archive.filename + "/" + view.prefix + view.nodes[view.cursor].name
}

func phpxPharIterCurrent(rt *runner.Runtime, value any) any {
	view := pharViewOf(value)
	if view == nil || view.cursor >= len(view.nodes) {
		return nil
	}
	return pharFileObject(rt, view, &view.nodes[view.cursor])
}

func phpxPharIterChildren(rt *runner.Runtime, value any) any {
	view := pharViewOf(value)
	if view == nil || view.cursor >= len(view.nodes) {
		return nil
	}
	node := view.nodes[view.cursor]
	if !node.dir {
		return nil
	}
	child := &pharView{archive: view.archive, prefix: view.prefix + node.name + "/"}
	return pharNewObject(rt, "PharData", child)
}

func phpxPharIterSeek(value any, offset int64) bool {
	view := pharViewOf(value)
	if view == nil {
		return false
	}
	if len(view.nodes) == 0 {
		view.rebuild()
	}
	if offset < 0 || int(offset) > len(view.nodes) {
		return false
	}
	view.cursor = int(offset)
	return true
}

func pharOffsetName(view *pharView, offset any) string {
	name, ok := offset.(string)
	if !ok {
		return ""
	}
	name = pharCleanName(name)
	if name == "" {
		return ""
	}
	return view.prefix + name
}

func (v *pharView) find(offset any) *pharEntry {
	name := pharOffsetName(v, offset)
	if name == "" {
		return nil
	}
	for _, entry := range v.archive.entries {
		if entry.name == name {
			return entry
		}
	}
	return nil
}

func phpxPharOffsetExists(value any, offset any) bool {
	view := pharViewOf(value)
	if view == nil {
		return false
	}
	if entry := view.find(offset); entry != nil {
		return true
	}
	name := pharOffsetName(view, offset)
	if name == "" {
		return false
	}
	for _, entry := range view.archive.entries {
		if strings.HasPrefix(entry.name, name+"/") {
			return true
		}
	}
	return false
}

func phpxPharOffsetGet(rt *runner.Runtime, value any, offset any) any {
	view := pharViewOf(value)
	if view == nil {
		return nil
	}
	name := pharOffsetName(view, offset)
	if name == "" {
		return nil
	}
	if entry := view.find(offset); entry != nil {
		node := &pharNode{name: entry.name, dir: entry.dir}
		if !entry.dir {
			node.entry = entry
		}
		return pharFileObject(rt, &pharView{archive: view.archive}, node)
	}
	for _, entry := range view.archive.entries {
		if strings.HasPrefix(entry.name, name+"/") {
			return pharFileObject(rt, &pharView{archive: view.archive}, &pharNode{name: name, dir: true})
		}
	}
	return nil
}

func phpxPharOffsetSet(obj *model.Object, offset any, content any) bool {
	view := pharViewOf(obj)
	if view == nil {
		return false
	}
	text, ok := content.(string)
	if !ok {
		return false
	}
	name := pharOffsetName(view, offset)
	if name == "" {
		return false
	}
	view.archive.put(&pharEntry{name: name, data: []byte(text), mode: 0644, modified: time.Now()})
	return view.archive.save() == nil
}

func phpxPharOffsetUnset(obj *model.Object, offset any) bool {
	view := pharViewOf(obj)
	if view == nil {
		return false
	}
	name := pharOffsetName(view, offset)
	if name == "" {
		return false
	}
	kept := view.archive.entries[:0]
	for _, entry := range view.archive.entries {
		if entry.name != name {
			kept = append(kept, entry)
		}
	}
	view.archive.entries = kept
	return view.archive.save() == nil
}
