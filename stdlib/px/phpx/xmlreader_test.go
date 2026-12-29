//go:build phpx

package phpx

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPhpxXMLReaderWalk(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "doc.xml")
	source := `<?xml version="1.0"?><root a="1"><item id="i1">alpha</item><empty/></root>`
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	reader := newXMLReader(nil)
	if !reader.Open(path) {
		t.Fatal("Open() = false")
	}
	if reader.NodeType != 0 {
		t.Fatal("Open() positioned on a node before read")
	}
	if !reader.Next() || reader.NodeType != 1 || reader.Name != "root" || reader.GetAttribute("a") != "1" {
		t.Fatalf("Next() = %+v, want root element", reader)
	}
	if reader.Next("item") || reader.NodeType != 0 {
		t.Fatalf("Next(item) from the root = %+v, want no sibling", reader)
	}
	if !reader.Open(path) || !reader.Next("root") || !reader.Read() || reader.LocalName != "item" || reader.GetAttribute("id") != "i1" {
		t.Fatalf("root then read = %+v, want item", reader)
	}
	element, ok := reader.Expand().(*DOMElement)
	if !ok || element.GetAttribute("id") != "i1" || strings.TrimSpace(element.TextContent) != "alpha" {
		t.Fatalf("Expand() = %#v", reader.Expand())
	}
	if !reader.Read() || reader.NodeType != 3 || reader.Value != "alpha" {
		t.Fatalf("Read() text = %+v", reader)
	}
	if reader.ReadString() != "alpha" {
		t.Errorf("ReadString() = %q", reader.ReadString())
	}
	if !reader.Read() || reader.NodeType != 15 || reader.Name != "item" {
		t.Fatalf("Read() end item = %+v", reader)
	}
	if !reader.Read() || reader.LocalName != "empty" || !reader.IsEmptyElement {
		t.Fatalf("Read() empty = %+v", reader)
	}
	if !reader.Read() || reader.NodeType != 15 || reader.Name != "root" {
		t.Fatalf("Read() end root = %+v", reader)
	}
	if reader.Read() || reader.NodeType != 0 {
		t.Fatalf("Read() past the end = %+v", reader)
	}
	reader.Close()
}

func TestPhpxXMLReaderZipWrapper(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "book.zip")
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	writer := zip.NewWriter(file)
	part, err := writer.Create("part.xml")
	if err != nil {
		t.Fatalf("create entry: %v", err)
	}
	if _, err := part.Write([]byte("<part><v>zip text</v></part>")); err != nil {
		t.Fatalf("write entry: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	file.Close()

	reader := newXMLReader(nil)
	if !reader.Open("zip://" + path + "#part.xml") {
		t.Fatal("Open(zip) = false")
	}
	if !reader.Next() || reader.Name != "part" || !reader.Read() || reader.Name != "v" {
		t.Fatalf("zip walk = %+v", reader)
	}
	if got := reader.ReadString(); got != "zip text" {
		t.Errorf("ReadString() = %q, want zip text", got)
	}
	reader.Close()
}
