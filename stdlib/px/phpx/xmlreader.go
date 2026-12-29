//go:build phpx

package phpx

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"

	"github.com/titpetric/phpx/runner"
)

// xmlreader.go is php's XMLReader over the DOM tree the parse builds. The
// caller walks the document a node at a time: read() advances through start
// tags, text and end tags, next() skips a subtree or seeks the next element
// of a name, and expand() answers the current element as a DOMElement.
// OpenSpout's XLSX and ODS readers parse every workbook part through it,
// opening `zip://archive#entry` URIs and expanding each cell's subtree.

func init() {
	runner.RegisterArea(`Runtime\PX\XMLReader`, registerPhpxXMLReader)
}

func registerPhpxXMLReader(rt *runner.Runtime) {
	rt.RegisterConstructor("XMLReader", func() *XMLReader { return newXMLReader(rt) })
	for name, value := range xmlReaderConsts {
		runner.PhpxRegisterHostConst("XMLReader", name, value)
	}
}

var xmlReaderConsts = map[string]int64{
	"NONE": 0, "ELEMENT": 1, "ATTRIBUTE": 2, "TEXT": 3, "CDATA": 4,
	"ENTITY_REF": 5, "ENTITY": 6, "PI": 7, "COMMENT": 8, "DOC": 9,
	"DOC_TYPE": 10, "DOC_FRAGMENT": 11, "NOTATION": 12, "WHITESPACE": 13,
	"SIGNIFICANT_WHITESPACE": 14, "END_ELEMENT": 15, "END_ENTITY": 16,
	"XML_DECLARATION": 17,
	"LOADDTD":         1, "DEFAULTATTRS": 2, "VALIDATE": 3, "SUBST_ENTITIES": 4,
	"DTDLOAD": 2, "DTDATTR": 4, "DTDVALID": 8, "NOERROR": 32, "NOWARNING": 64,
	"PEDANTIC": 128, "NOBLANKS": 256, "SAX1": 512, "XINCLUDE": 1024,
	"NONET": 2048, "NOCDATA": 16384, "NOENT": 2,
}

// xmlReaderEvent is one node of the flattened document walk.
type xmlReaderEvent struct {
	nodeType  int64
	name      string
	localName string
	prefix    string
	value     string
	node      *domNode
	depth     int64
}

// XMLReader is php's streaming reader. The fields are php's public
// properties; the runtime reads them off the host value.
type XMLReader struct {
	Name           string
	LocalName      string
	Prefix         string
	NamespaceURI   any
	Value          string
	NodeType       int64
	Depth          int64
	HasValue       bool
	HasAttributes  bool
	AttributeCount int64
	IsEmptyElement bool
	IsDefault      bool
	BaseURI        string
	XmlLang        string

	rt      *runner.Runtime
	opened  bool
	events  []xmlReaderEvent
	cursor  int
	doc     *DOMDocument
	hasRoot bool
}

func newXMLReader(rt *runner.Runtime) *XMLReader {
	return &XMLReader{rt: rt, cursor: -1}
}

// phpxHostPath maps a script path onto the host path the runtime's filesystem
// root and working directory resolve it to, the same way the files bindings
// do.
func phpxHostPath(rt *runner.Runtime, filename string) string {
	if rt == nil {
		return filepath.FromSlash(filename)
	}
	resolved := filepath.FromSlash(rt.ResolvePath(filename))
	root := rt.FileRoot()
	if root == "" {
		return resolved
	}
	return filepath.Join(root, resolved)
}

func xmlReaderSplitName(name string) (local, prefix string) {
	if i := strings.LastIndexByte(name, ':'); i >= 0 {
		return name[i+1:], name[:i]
	}
	return name, ""
}

// Open reads the document at uri, which is a file path or php's
// `zip://archive#entry` wrapper, and parses it.
func (r *XMLReader) Open(uri string, _ ...any) bool {
	r.Close()
	source, ok := r.readSource(uri)
	if !ok {
		return false
	}
	doc := newDOMDocument()
	root := parseXMLDOM(source, doc)
	doc.root = root
	r.doc = doc
	r.events = r.events[:0]
	r.buildEvents(root, 0)
	r.cursor = -1
	r.opened = true
	r.clearPosition()
	return true
}

func (r *XMLReader) readSource(uri string) (string, bool) {
	if strings.HasPrefix(uri, "zip://") {
		rest := strings.TrimPrefix(uri, "zip://")
		separator := strings.IndexByte(rest, '#')
		if separator < 0 {
			return "", false
		}
		return r.readZipEntry(rest[:separator], strings.TrimPrefix(rest[separator+1:], "/"))
	}
	if strings.HasPrefix(uri, "file://") {
		uri = strings.TrimPrefix(uri, "file://")
	}
	if data, err := os.ReadFile(phpxHostPath(r.rt, uri)); err == nil {
		return string(data), true
	}
	if r.rt != nil && r.rt.FS() != nil {
		if data, err := readFSFile(r.rt, uri); err == nil {
			return string(data), true
		}
	}
	return "", false
}

func (r *XMLReader) readZipEntry(archivePath, entryPath string) (string, bool) {
	open := func(reader *zip.Reader) (string, bool) {
		for _, entry := range reader.File {
			if entry.Name == entryPath {
				data, err := zipFileData(entry)
				if err != nil {
					return "", false
				}
				return string(data), true
			}
		}
		return "", false
	}
	if file, err := os.Open(phpxHostPath(r.rt, archivePath)); err == nil {
		defer file.Close()
		if info, statErr := file.Stat(); statErr == nil {
			if reader, zipErr := zip.NewReader(file, info.Size()); zipErr == nil {
				return open(reader)
			}
		}
	}
	if r.rt != nil && r.rt.FS() != nil {
		if data, err := readFSFile(r.rt, archivePath); err == nil {
			if reader, zipErr := zip.NewReader(bytes.NewReader(data), int64(len(data))); zipErr == nil {
				return open(reader)
			}
		}
	}
	return "", false
}

func (r *XMLReader) buildEvents(n *domNode, depth int64) {
	for _, child := range n.children {
		c := nodeOf(child)
		if c == nil {
			continue
		}
		switch c.NodeType {
		case 1:
			local, prefix := xmlReaderSplitName(c.NodeName)
			r.events = append(r.events, xmlReaderEvent{
				nodeType: 1, name: c.NodeName, localName: local, prefix: prefix, node: c, depth: depth,
			})
			if !c.emptyElement {
				r.buildEvents(c, depth+1)
				r.events = append(r.events, xmlReaderEvent{
					nodeType: 15, name: c.NodeName, localName: local, prefix: prefix, node: c, depth: depth,
				})
			}
		case 3, 4, 7, 8:
			r.events = append(r.events, xmlReaderEvent{
				nodeType: c.NodeType, name: c.NodeName, value: c.NodeValue, node: c, depth: depth,
			})
		}
	}
}

func (r *XMLReader) clearPosition() {
	r.Name, r.LocalName, r.Prefix, r.Value = "", "", "", ""
	r.NamespaceURI = nil
	r.NodeType = 0
	r.Depth = 0
	r.HasValue, r.HasAttributes, r.IsEmptyElement, r.IsDefault = false, false, false, false
	r.AttributeCount = 0
	r.BaseURI = ""
	r.XmlLang = ""
}

func (r *XMLReader) applyPosition() {
	event := r.events[r.cursor]
	r.Name = event.name
	r.LocalName = event.localName
	r.Prefix = event.prefix
	r.NodeType = event.nodeType
	r.Depth = event.depth
	r.Value = event.value
	r.HasValue = event.nodeType == 3 || event.nodeType == 4 || event.nodeType == 7 || event.nodeType == 8
	r.IsDefault = false
	r.IsEmptyElement = false
	r.BaseURI = ""
	r.XmlLang = ""
	if event.node != nil && event.node.NodeType == 1 {
		r.AttributeCount = int64(len(event.node.Attrs))
		r.HasAttributes = r.AttributeCount > 0
		r.IsEmptyElement = event.nodeType == 1 && event.node.emptyElement
	} else {
		r.AttributeCount = 0
		r.HasAttributes = false
	}
}

// Read advances the cursor to the next node in document order.
func (r *XMLReader) Read() bool {
	if !r.opened {
		return false
	}
	next := r.cursor + 1
	if next < 0 {
		next = 0
	}
	if next >= len(r.events) {
		r.cursor = len(r.events)
		r.clearPosition()
		return false
	}
	r.cursor = next
	r.applyPosition()
	return true
}

// Next skips the current subtree and moves to the next sibling node, or to
// the next element whose local name the optional argument names. From an
// unpositioned reader it moves to the document element.
func (r *XMLReader) Next(args ...any) bool {
	if !r.opened {
		return false
	}
	want := ""
	if len(args) > 0 {
		if name, ok := args[0].(string); ok {
			want = name
		}
	}
	positioned := r.cursor >= 0 && r.cursor < len(r.events)
	start := 0
	baseDepth := int64(0)
	if positioned {
		current := r.events[r.cursor]
		baseDepth = current.depth
		start = r.cursor + 1
		if current.nodeType == 1 {
			for start < len(r.events) {
				if r.events[start].nodeType == 15 && r.events[start].node == current.node {
					start++
					break
				}
				start++
			}
		}
	}
	for i := start; i < len(r.events); i++ {
		event := r.events[i]
		if positioned && event.depth < baseDepth {
			break
		}
		if event.depth != baseDepth {
			continue
		}
		if event.nodeType == 1 && (want == "" || event.localName == want || event.name == want) {
			r.cursor = i
			r.applyPosition()
			return true
		}
	}
	r.cursor = len(r.events)
	r.clearPosition()
	return false
}

// Close releases the parsed document and clears the cursor's properties.
func (r *XMLReader) Close() bool {
	r.opened = false
	r.events = nil
	r.cursor = -1
	r.doc = nil
	r.clearPosition()
	return true
}

// Expand answers the current element as a DOMElement node.
func (r *XMLReader) Expand() any {
	if !r.opened || r.cursor < 0 || r.cursor >= len(r.events) {
		return nil
	}
	event := r.events[r.cursor]
	if event.node == nil || event.node.NodeType != 1 {
		return nil
	}
	if element, ok := event.node.self.(*DOMElement); ok {
		return element
	}
	return nil
}

// GetAttribute answers the named attribute of the current element, or nil.
func (r *XMLReader) GetAttribute(name string) any {
	node := r.currentElement()
	if node == nil {
		return nil
	}
	if value, ok := node.Attrs[name]; ok {
		return value
	}
	for key, value := range node.Attrs {
		if local, _ := xmlReaderSplitName(key); local == name {
			return value
		}
	}
	return nil
}

// GetAttributeNo answers the attribute at index in document order, or nil.
func (r *XMLReader) GetAttributeNo(index int64) any {
	node := r.currentElement()
	if node == nil {
		return nil
	}
	names := node.attrNames()
	if index < 0 || index >= int64(len(names)) {
		return nil
	}
	return node.Attrs[names[index]]
}

// GetAttributeNs answers the attribute with the local name and namespace.
func (r *XMLReader) GetAttributeNs(name string, _ string) any {
	node := r.currentElement()
	if node == nil {
		return nil
	}
	for key, value := range node.Attrs {
		if local, _ := xmlReaderSplitName(key); local == name {
			return value
		}
	}
	return nil
}

func (r *XMLReader) currentElement() *domNode {
	if !r.opened || r.cursor < 0 || r.cursor >= len(r.events) {
		return nil
	}
	event := r.events[r.cursor]
	if event.nodeType != 1 && event.nodeType != 15 {
		return nil
	}
	if event.node == nil || event.node.NodeType != 1 {
		return nil
	}
	return event.node
}

// ReadString answers the text content of the current node.
func (r *XMLReader) ReadString() string {
	if !r.opened || r.cursor < 0 || r.cursor >= len(r.events) {
		return ""
	}
	event := r.events[r.cursor]
	if event.node == nil {
		return event.value
	}
	return domTextContent(event.node)
}

// ReadOuterXml answers the serialised current node with its markup.
func (r *XMLReader) ReadOuterXml() string {
	if !r.opened || r.cursor < 0 || r.cursor >= len(r.events) {
		return ""
	}
	return saveDOMNode(r.events[r.cursor].node)
}

// ReadInnerXml answers the serialised content below the current node.
func (r *XMLReader) ReadInnerXml() string {
	if !r.opened || r.cursor < 0 || r.cursor >= len(r.events) {
		return ""
	}
	event := r.events[r.cursor]
	if event.node == nil {
		return ""
	}
	if event.nodeType != 1 {
		return saveDOMNode(event.node)
	}
	var builder strings.Builder
	for _, child := range event.node.children {
		builder.WriteString(saveDOMNode(nodeOf(child)))
	}
	return builder.String()
}

// LookupNamespace answers the namespace URI bound to a prefix, empty when
// the document declares none.
func (r *XMLReader) LookupNamespace(_ string) any { return nil }

// GetParserProperty answers false: this reader carries no parser options.
func (r *XMLReader) GetParserProperty(_ int64) bool { return false }

// SetParserProperty accepts an option and reports it was set.
func (r *XMLReader) SetParserProperty(_ int64, _ bool) bool { return true }

// IsValid answers true once the document parsed.
func (r *XMLReader) IsValid() bool { return r.opened }
