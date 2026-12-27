//go:build phpx

package phpx

import (
	"encoding/base64"
	"encoding/xml"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/titpetric/phpx/internal/phpval"
	"github.com/titpetric/phpx/model"
	"github.com/titpetric/phpx/runner"
)

// simplexml.go binds the SimpleXML read surface a spreadsheet reader walks:
// simplexml_load_string, the SimpleXMLElement class, child and attribute
// access, children(), attributes(), xpath() and the string cast. PhpSpreadsheet
// reads the XLSX its own writer produced through it, so the shape here is the
// one that reader asks for and not every method php documents.
//
// The tree the parse builds is a Go value held on the object; the class is a
// script class declared from the source below, so instanceof, a typed
// parameter and foreach answer the way php's do.

func init() {
	runner.RegisterArea(`Runtime\PX\SimpleXML`, registerPhpxSimpleXML)
}

// registerPhpxSimpleXML declares the classes and the parse the reader calls.
func registerPhpxSimpleXML(rt *runner.Runtime) {
	// The source is a local so the installer holds no package-level table.
	const source = `<?php
class SimpleXMLElement implements Iterator, Countable, ArrayAccess, Stringable {
    public function __construct($data, int $options = 0, bool $dataIsURL = false, string $ns = '', bool $isPrefix = false) {
        if (!phpx_simplexml_init($this, (string) $data, $ns, $dataIsURL)) {
            throw new Exception('simplexml: the document did not parse');
        }
    }
    public function __get(string $name) { return phpx_simplexml_child($this, $name); }
    public function __isset(string $name) { return phpx_simplexml_has_child($this, $name); }
    public function __toString(): string { return phpx_simplexml_text($this); }
    public function children($ns = null) { return phpx_simplexml_children($this, $ns); }
    public function attributes($ns = null) { return phpx_simplexml_attributes($this, $ns); }
    public function xpath(string $path) { return phpx_simplexml_xpath($this, $path); }
    public function registerXPathNamespace(string $prefix, string $uri) { phpx_simplexml_register($this, $prefix, $uri); return true; }
    public function getName() { return phpx_simplexml_name($this); }
    public function asXML($filename = null) { return phpx_simplexml_as_xml($this, $filename); }
    public function saveXML($filename = null) { return phpx_simplexml_as_xml($this, $filename); }
    public function addChild(string $name, $value = null, $ns = null) { return phpx_simplexml_add_child($this, $name, $value === null ? '' : (string) $value, $ns); }
    public function addAttribute(string $name, $value = null, $ns = null) { phpx_simplexml_add_attribute($this, $name, (string) $value, $ns); }
    public function count(): int { return phpx_simplexml_count($this); }
    public function rewind(): void { phpx_simplexml_iter_rewind($this); }
    public function valid(): bool { return phpx_simplexml_iter_valid($this); }
    public function current(): mixed { return phpx_simplexml_iter_current($this); }
    public function key(): mixed { return phpx_simplexml_iter_key($this); }
    public function next(): void { phpx_simplexml_iter_next($this); }
    public function hasChildren(): bool { return phpx_simplexml_iter_has_children($this); }
    public function getChildren() { return phpx_simplexml_iter_children($this); }
    public function offsetExists($offset): bool { return phpx_simplexml_offset_exists($this, $offset); }
    public function offsetGet($offset): mixed { return phpx_simplexml_offset_get($this, $offset); }
    public function offsetSet($offset, $value): void {}
    public function offsetUnset($offset): void {}
}
class SimpleXMLIterator extends SimpleXMLElement {}
`
	// SimpleXMLElement is a parsed element, its children and its attributes.
	rt.RegisterClassSource("host:simplexml.php", source, "SimpleXMLElement", "SimpleXMLIterator")

	// simplexml_load_string parses a document held in a string.
	rt.RegisterFunc("simplexml_load_string", func(data string, rest ...any) any {
		root, doc, ok := parseSimpleXML(data)
		if !ok {
			return false
		}
		return phpxSimpleXMLObject(rt, &simpleXMLSet{doc: doc, nodes: []*simpleXMLNode{root}, childIter: true})
	})
	// simplexml_load_file parses a document held in a file.
	rt.RegisterFunc("simplexml_load_file", func(path string, rest ...any) any {
		data, err := readSimpleXMLFile(path)
		if err != nil {
			return false
		}
		root, doc, ok := parseSimpleXML(data)
		if !ok {
			return false
		}
		return phpxSimpleXMLObject(rt, &simpleXMLSet{doc: doc, nodes: []*simpleXMLNode{root}, childIter: true})
	})
	// simplexml_import_dom reads a DOM document or element into SimpleXML.
	rt.RegisterFunc("simplexml_import_dom", func(value any) (any, error) {
		if value == nil {
			return nil, &simpleXMLTypeError{message: "simplexml_import_dom(): Argument #1 ($node) must be of type object, null given"}
		}
		var node *simpleXMLNode
		switch v := value.(type) {
		case *DOMDocument:
			if v == nil || v.DocumentElement == nil {
				rt.PhpxWarning(2, "simplexml_import_dom(): Invalid Nodetype to import")
				return nil, nil
			}
			node = simpleXMLFromDOM(&v.DocumentElement.domNode)
		case *DOMElement:
			if v == nil {
				return nil, nil
			}
			node = simpleXMLFromDOM(&v.domNode)
		case *model.Object:
			return nil, &simpleXMLTypeError{message: "simplexml_import_dom(): Argument #1 ($node) must be a valid XML node"}
		default:
			if kind := simpleXMLArgType(value); kind != "" {
				return nil, &simpleXMLTypeError{message: "simplexml_import_dom(): Argument #1 ($node) must be of type object, " + kind + " given"}
			}
			rt.PhpxWarning(2, "simplexml_import_dom(): Invalid Nodetype to import")
			return nil, nil
		}
		if node == nil {
			return nil, nil
		}
		node.root = true
		return phpxSimpleXMLObject(rt, &simpleXMLSet{doc: &simpleXMLDoc{}, nodes: []*simpleXMLNode{node}, childIter: true}), nil
	})
	// phpx_simplexml_init sets the parsed document on a constructor instance.
	rt.RegisterFunc("phpx_simplexml_init", func(obj *model.Object, data string, ns string, _ bool) bool {
		root, doc, ok := parseSimpleXML(data)
		if !ok {
			return false
		}
		obj.PhpxHost = &simpleXMLSet{doc: doc, nodes: []*simpleXMLNode{root}, nsParam: ns, childIter: true}
		return true
	})
	// phpx_simplexml_child reads a child element, or an attribute in attribute mode.
	rt.RegisterFunc("phpx_simplexml_child", func(value any, name string) any {
		set, ok := simpleXMLSetOf(value)
		if !ok {
			return simpleXMLMissingObject(rt, simpleXMLClassOf(value), set)
		}
		if set.attrMode {
			return simpleXMLAttributeValue(set.attrs, name)
		}
		from := set.nodes
		if set.view != nil {
			from = set.view
		}
		nodes := simpleXMLChildNodes(from, name)
		if len(nodes) == 0 {
			// php answers an empty element here: `if ($x->child)` is false,
			// isset() is false and an attributes() read answers nothing.
			return simpleXMLMissingObject(rt, simpleXMLClassOf(value), set)
		}
		return phpxSimpleXMLObjectOf(rt, value, &simpleXMLSet{doc: set.doc, nodes: nodes})
	})
	// phpx_simplexml_has_child reports whether a child of that name exists.
	rt.RegisterFunc("phpx_simplexml_has_child", func(value any, name string) bool {
		set, ok := simpleXMLSetOf(value)
		if !ok {
			return false
		}
		if set.attrMode {
			return simpleXMLAttributeIndex(set.attrs, name) >= 0
		}
		from := set.nodes
		if set.view != nil {
			from = set.view
		}
		return len(simpleXMLChildNodes(from, name)) > 0
	})
	// phpx_simplexml_text reads the element's text.
	rt.RegisterFunc("phpx_simplexml_text", func(value any) string {
		set, ok := simpleXMLSetOf(value)
		if !ok {
			return ""
		}
		return simpleXMLText(set)
	})
	// phpx_simplexml_children lists the children in a namespace.
	rt.RegisterFunc("phpx_simplexml_children", func(value any, ns any) any {
		set, ok := simpleXMLSetOf(value)
		if !ok || set.attrMode {
			return simpleXMLMissingObject(rt, simpleXMLClassOf(value), set)
		}
		given := simpleXMLNamespaceArg(set, ns)
		var nodes []*simpleXMLNode
		for _, n := range set.nodes {
			want := given
			if want == "" {
				want = n.space
			}
			for _, c := range n.children {
				if c.space == want {
					nodes = append(nodes, c)
				}
			}
		}
		view := set.view
		if view == nil {
			view = set.nodes
		}
		return phpxSimpleXMLObjectOf(rt, value, &simpleXMLSet{doc: set.doc, nodes: nodes, view: view})
	})
	// phpx_simplexml_attributes lists the attributes in a namespace.
	rt.RegisterFunc("phpx_simplexml_attributes", func(value any, ns any) any {
		set, ok := simpleXMLSetOf(value)
		if !ok {
			return simpleXMLMissingObject(rt, simpleXMLClassOf(value), nil)
		}
		given := simpleXMLNamespaceArg(set, ns)
		attrs := simpleXMLAttributeNodes(set.nodes, given)
		return phpxSimpleXMLObjectOf(rt, value, &simpleXMLSet{doc: set.doc, attrs: attrs, attrMode: true})
	})
	// phpx_simplexml_offset_get reads an attribute, a child by index or a name.
	rt.RegisterFunc("phpx_simplexml_offset_get", func(value any, offset any) any {
		set, ok := simpleXMLSetOf(value)
		if !ok {
			return nil
		}
		if set.attrMode {
			return simpleXMLAttributeValue(set.attrs, simpleXMLKeyString(offset))
		}
		if index, isIndex := simpleXMLIndex(offset); isIndex {
			if index < 0 || index >= int64(len(set.nodes)) {
				return nil
			}
			return phpxSimpleXMLObjectOf(rt, value, &simpleXMLSet{doc: set.doc, nodes: []*simpleXMLNode{set.nodes[index]}, childIter: true})
		}
		return simpleXMLAttributeValue(simpleXMLFirstAttrs(set.nodes), simpleXMLKeyString(offset))
	})
	// phpx_simplexml_offset_exists reports whether an offset is set.
	rt.RegisterFunc("phpx_simplexml_offset_exists", func(value any, offset any) bool {
		set, ok := simpleXMLSetOf(value)
		if !ok {
			return false
		}
		if set.attrMode {
			return simpleXMLAttributeIndex(set.attrs, simpleXMLKeyString(offset)) >= 0
		}
		if index, isIndex := simpleXMLIndex(offset); isIndex {
			return index >= 0 && index < int64(len(set.nodes))
		}
		return simpleXMLAttributeIndex(simpleXMLFirstAttrs(set.nodes), simpleXMLKeyString(offset)) >= 0
	})
	// phpx_simplexml_count answers php's count: a child-iterating element
	// counts its children, a named set counts its nodes, and an attribute
	// set counts its attributes.
	rt.RegisterFunc("phpx_simplexml_count", func(value any) int64 {
		set, ok := simpleXMLSetOf(value)
		if !ok {
			return 0
		}
		if set.attrMode {
			return int64(len(set.attrs))
		}
		if len(set.nodes) == 0 {
			return 0
		}
		if set.childIter && len(set.nodes) == 1 {
			return int64(len(set.nodes[0].children))
		}
		return int64(len(set.nodes))
	})
	// phpx_simplexml_iter_rewind resets the iterator cursor.
	rt.RegisterFunc("phpx_simplexml_iter_rewind", func(value any) {
		if set, ok := simpleXMLSetOf(value); ok && set != nil {
			set.iterPos = 0
		}
	})
	// phpx_simplexml_iter_valid reports whether the cursor holds an item.
	rt.RegisterFunc("phpx_simplexml_iter_valid", func(value any) bool {
		set, ok := simpleXMLSetOf(value)
		if !ok || set == nil {
			return false
		}
		return set.iterPos >= 0 && set.iterPos < len(simpleXMLIterItems(set))
	})
	// phpx_simplexml_iter_current answers the element or attribute at the cursor.
	rt.RegisterFunc("phpx_simplexml_iter_current", func(value any) any {
		set, ok := simpleXMLSetOf(value)
		if !ok || set == nil {
			return nil
		}
		items := simpleXMLIterItems(set)
		if set.iterPos < 0 || set.iterPos >= len(items) {
			return nil
		}
		return simpleXMLIterObject(rt, value, set.doc, items[set.iterPos])
	})
	// phpx_simplexml_iter_key answers the element or attribute name at the cursor.
	rt.RegisterFunc("phpx_simplexml_iter_key", func(value any) any {
		set, ok := simpleXMLSetOf(value)
		if !ok || set == nil {
			return nil
		}
		items := simpleXMLIterItems(set)
		if set.iterPos < 0 || set.iterPos >= len(items) {
			return nil
		}
		return items[set.iterPos].key
	})
	// phpx_simplexml_iter_next advances the iterator cursor.
	rt.RegisterFunc("phpx_simplexml_iter_next", func(value any) {
		if set, ok := simpleXMLSetOf(value); ok && set != nil {
			set.iterPos++
		}
	})
	// phpx_simplexml_iter_has_children reports whether the current element has children.
	rt.RegisterFunc("phpx_simplexml_iter_has_children", func(value any) bool {
		set, ok := simpleXMLSetOf(value)
		if !ok || set == nil {
			return false
		}
		items := simpleXMLIterItems(set)
		if set.iterPos < 0 || set.iterPos >= len(items) {
			return false
		}
		it := items[set.iterPos]
		return !it.isAttr && it.node != nil && len(it.node.children) > 0
	})
	// phpx_simplexml_iter_children answers the iterator over the current element.
	rt.RegisterFunc("phpx_simplexml_iter_children", func(value any) any {
		set, ok := simpleXMLSetOf(value)
		if !ok || set == nil {
			return simpleXMLMissingObject(rt, simpleXMLClassOf(value), nil)
		}
		items := simpleXMLIterItems(set)
		if set.iterPos < 0 || set.iterPos >= len(items) {
			return simpleXMLMissingObject(rt, simpleXMLClassOf(value), set)
		}
		return simpleXMLIterObject(rt, value, set.doc, items[set.iterPos])
	})
	// phpx_simplexml_name reads the element or attribute name.
	rt.RegisterFunc("phpx_simplexml_name", func(value any) string {
		set, ok := simpleXMLSetOf(value)
		if !ok {
			return ""
		}
		if set.attrMode {
			if len(set.attrs) > 0 {
				return set.attrs[0].name
			}
			return ""
		}
		if len(set.nodes) > 0 {
			return set.nodes[0].name
		}
		return ""
	})
	// phpx_simplexml_register records an xpath prefix for the document.
	rt.RegisterFunc("phpx_simplexml_register", func(value any, prefix, uri string) bool {
		set, ok := simpleXMLSetOf(value)
		if !ok || set.doc == nil {
			return false
		}
		if set.doc.ns == nil {
			set.doc.ns = map[string]string{}
		}
		set.doc.ns[prefix] = uri
		return true
	})
	// phpx_simplexml_as_xml writes an element or attribute back as XML, or to a file.
	rt.RegisterFunc("phpx_simplexml_as_xml", func(value any, filename any) any {
		set, ok := simpleXMLSetOf(value)
		if !ok {
			return false
		}
		var b strings.Builder
		if set.attrMode {
			if len(set.attrs) > 0 {
				attr := set.attrs[0]
				b.WriteByte(' ')
				writeSimpleXMLQName(&b, attr.prefix, attr.name)
				b.WriteString(`="`)
				b.WriteString(simpleXMLEscapeAttr(attr.value))
				b.WriteByte('"')
			}
		} else {
			root := false
			for _, n := range set.nodes {
				if n.root {
					root = true
					b.WriteString("<?xml version=\"1.0\"?>\n")
				}
				writeSimpleXMLNode(&b, n)
			}
			if root {
				b.WriteByte('\n')
			}
		}
		out := b.String()
		if filename != nil {
			path := phpval.String(filename)
			if path == "" {
				return false
			}
			if err := os.WriteFile(path, []byte(out), 0644); err != nil {
				return false
			}
			return true
		}
		return out
	})
	// phpx_simplexml_add_child appends a child element.
	rt.RegisterFunc("phpx_simplexml_add_child", func(value any, name, text string, ns any) any {
		set, ok := simpleXMLSetOf(value)
		if !ok || set == nil || len(set.nodes) == 0 {
			return simpleXMLMissingObject(rt, simpleXMLClassOf(value), set)
		}
		parent := set.nodes[0]
		node := &simpleXMLNode{name: name, space: parent.space, parent: parent}
		if text != "" {
			appendSimpleXMLText(node, text)
		}
		parent.children = append(parent.children, node)
		parent.content = append(parent.content, simpleXMLContent{kind: simpleXMLContentChild, node: node})
		return phpxSimpleXMLObjectOf(rt, value, &simpleXMLSet{doc: set.doc, nodes: []*simpleXMLNode{node}, childIter: true})
	})
	// phpx_simplexml_add_attribute appends an attribute.
	rt.RegisterFunc("phpx_simplexml_add_attribute", func(value any, name, text string, ns any) bool {
		set, ok := simpleXMLSetOf(value)
		if !ok || set == nil || len(set.nodes) == 0 {
			return false
		}
		set.nodes[0].attrs = append(set.nodes[0].attrs, simpleXMLAttr{name: name, value: text})
		return true
	})
	// phpx_simplexml_xpath evaluates an xpath expression.
	rt.RegisterFunc("phpx_simplexml_xpath", func(value any, path string) any {
		set, ok := simpleXMLSetOf(value)
		if !ok {
			return false
		}
		out, ok := simpleXMLXPathAll(rt, value, set, path)
		if !ok {
			return false
		}
		return out
	})
}

// simpleXMLNode is one element of the parsed tree. content holds the direct
// character data, comments and child elements in document order, while text
// is their concatenated character data for the casts php answers.
type simpleXMLNode struct {
	root     bool
	name     string
	prefix   string
	space    string
	nsDecls  []simpleXMLNSDecl
	attrs    []simpleXMLAttr
	children []*simpleXMLNode
	content  []simpleXMLContent
	text     string
	parent   *simpleXMLNode
}

// simpleXMLNSDecl is one xmlns or xmlns:prefix declaration on an element.
type simpleXMLNSDecl struct {
	prefix string
	uri    string
}

// simpleXMLContentKind names one item of an element's mixed content.
type simpleXMLContentKind int

const (
	simpleXMLContentText simpleXMLContentKind = iota + 1
	simpleXMLContentChild
	simpleXMLContentComment
	simpleXMLContentCData
)

// simpleXMLContent is one direct text run, comment or child element, kept in
// the order the document spelled it so asXML() round-trips the mixed content.
type simpleXMLContent struct {
	kind simpleXMLContentKind
	text string
	node *simpleXMLNode
}

// simpleXMLAttr is one attribute, its namespace and prefix kept for the
// prefixed read and serialisation.
type simpleXMLAttr struct {
	name   string
	prefix string
	space  string
	value  string
}

// appendSimpleXMLText records direct character data on an element, merging a
// run that follows another text run so an entity split stays one run.
func appendSimpleXMLText(n *simpleXMLNode, text string) {
	if text == "" {
		return
	}
	n.text += text
	if last := len(n.content) - 1; last >= 0 && n.content[last].kind == simpleXMLContentText {
		n.content[last].text += text
		return
	}
	n.content = append(n.content, simpleXMLContent{kind: simpleXMLContentText, text: text})
}

// appendSimpleXMLCData records a CDATA section. libxml merges a section that
// follows another section when the combined text does not hold "]]>", the
// terminator a CDATA body cannot spell.
func appendSimpleXMLCData(n *simpleXMLNode, text string) {
	n.text += text
	if last := len(n.content) - 1; last >= 0 && n.content[last].kind == simpleXMLContentCData && !strings.Contains(n.content[last].text+text, "]]>") {
		n.content[last].text += text
		return
	}
	n.content = append(n.content, simpleXMLContent{kind: simpleXMLContentCData, text: text})
}

// simpleXMLBaseScope answers the namespace bindings in force before the first
// element: the default namespace is empty and xml is bound to its fixed URI.
func simpleXMLBaseScope() map[string]string {
	return map[string]string{"": "", "xml": "http://www.w3.org/XML/1998/namespace"}
}

// simpleXMLApplyDecls copies a parent scope and applies the element's xmlns
// declarations, answering the new scope and the declarations in source order.
func simpleXMLApplyDecls(parent map[string]string, decls []simpleXMLNSDecl) map[string]string {
	if len(decls) == 0 {
		return parent
	}
	scope := make(map[string]string, len(parent)+len(decls))
	for key, value := range parent {
		scope[key] = value
	}
	for _, decl := range decls {
		scope[decl.prefix] = decl.uri
	}
	return scope
}

// simpleXMLDoc is what every wrapper of one document shares: the prefixes
// registerXPathNamespace recorded.
type simpleXMLDoc struct {
	ns map[string]string
}

// simpleXMLSet is the value behind one SimpleXMLElement: the elements the
// property, offset or xpath selected, or the attributes an attribute set holds.
type simpleXMLSet struct {
	doc   *simpleXMLDoc
	nodes []*simpleXMLNode
	// view is the element set a children() answer navigates from: php's
	// `$xml->children($ns)->item` selects the item children of the element
	// children() was called on, while the answer counts and iterates the
	// children themselves.
	view     []*simpleXMLNode
	attrs    []simpleXMLAttr
	attrMode bool
	nsParam  string
	// childIter marks an element object that counts and iterates its children
	// (the document element or an offset access), where a named set counts
	// and iterates its matched nodes.
	childIter bool
	// iterPos is the Iterator cursor over the set's items.
	iterPos int
}

// simpleXMLIterItem is one element or attribute the iterator yields.
type simpleXMLIterItem struct {
	key    string
	node   *simpleXMLNode
	attr   simpleXMLAttr
	isAttr bool
}

// simpleXMLIterItems answers what the iterator walks: an attribute set its
// attributes, a child-iterating element its children, and a named set its
// matched nodes.
func simpleXMLIterItems(set *simpleXMLSet) []simpleXMLIterItem {
	if set == nil {
		return nil
	}
	if set.attrMode {
		out := make([]simpleXMLIterItem, 0, len(set.attrs))
		for _, attr := range set.attrs {
			out = append(out, simpleXMLIterItem{key: attr.name, attr: attr, isAttr: true})
		}
		return out
	}
	if set.childIter && len(set.nodes) == 1 {
		children := set.nodes[0].children
		out := make([]simpleXMLIterItem, 0, len(children))
		for _, child := range children {
			out = append(out, simpleXMLIterItem{key: child.name, node: child})
		}
		return out
	}
	out := make([]simpleXMLIterItem, 0, len(set.nodes))
	for _, n := range set.nodes {
		out = append(out, simpleXMLIterItem{key: n.name, node: n})
	}
	return out
}

// simpleXMLIterObject builds the object the iterator yields for one item.
func simpleXMLIterObject(rt *runner.Runtime, from any, doc *simpleXMLDoc, item simpleXMLIterItem) any {
	if item.isAttr {
		return phpxSimpleXMLObjectOf(rt, from, &simpleXMLSet{doc: doc, attrs: []simpleXMLAttr{item.attr}, attrMode: true})
	}
	return phpxSimpleXMLObjectOf(rt, from, &simpleXMLSet{doc: doc, nodes: []*simpleXMLNode{item.node}, childIter: true})
}

// simpleXMLTypeError is the TypeError a bad import_dom argument raises.
type simpleXMLTypeError struct{ message string }

func (e *simpleXMLTypeError) Error() string          { return e.message }
func (e *simpleXMLTypeError) ThrowableClass() string { return "TypeError" }

// simpleXMLArgType names a scalar or array value the way php's TypeError does.
func simpleXMLArgType(value any) string {
	switch value.(type) {
	case string:
		return "string"
	case int64, int:
		return "int"
	case float64:
		return "float"
	case bool:
		return "bool"
	case *model.Array:
		return "array"
	}
	return ""
}

// PhpxTruthy makes an empty element false in a condition, as php's is: a set
// with no element, or one element with no child, text or attribute.
func (s *simpleXMLSet) PhpxTruthy() (bool, bool) {
	if s == nil {
		return false, true
	}
	if s.attrMode {
		return len(s.attrs) > 0, true
	}
	if len(s.nodes) == 0 {
		return false, true
	}
	if len(s.nodes) > 1 {
		return true, true
	}
	n := s.nodes[0]
	if len(n.children) > 0 || len(n.attrs) > 0 {
		return true, true
	}
	return n.text != "" && n.text != "0", true
}

// PhpxInt answers the number php's (int) cast reads from an element: its text.
func (s *simpleXMLSet) PhpxInt() (int64, bool) {
	return phpval.Int(simpleXMLText(s)), true
}

// PhpxFloat answers the number php's (float) cast reads from an element.
func (s *simpleXMLSet) PhpxFloat() (float64, bool) {
	return phpval.Float(simpleXMLText(s)), true
}

// Len is the count() of a set: its elements, or its attributes.
func (s *simpleXMLSet) Len() int {
	if s == nil {
		return 0
	}
	if s.attrMode {
		return len(s.attrs)
	}
	return len(s.nodes)
}

// parseSimpleXML reads a document into the tree, answering false where php
// answers false: an empty document or one libxml refuses.
func parseSimpleXML(data string) (*simpleXMLNode, *simpleXMLDoc, bool) {
	if strings.TrimSpace(data) == "" {
		return nil, nil, false
	}
	data, cdataTarget := prepareSimpleXMLCData(data)
	dec := xml.NewDecoder(strings.NewReader(data))
	dec.Strict = true
	doc := &simpleXMLDoc{}
	var root *simpleXMLNode
	stack := []*simpleXMLNode{}
	scopes := []map[string]string{simpleXMLBaseScope()}
	for {
		token, err := dec.RawToken()
		if err == io.EOF {
			break
		}
		if err != nil {
			if root == nil {
				return nil, nil, false
			}
			// A later token libxml would warn about still leaves the tree php
			// answers, so the parse keeps what it read.
			break
		}
		switch t := token.(type) {
		case xml.StartElement:
			var decls []simpleXMLNSDecl
			for _, attr := range t.Attr {
				if attr.Name.Space == "" && attr.Name.Local == "xmlns" {
					decls = append(decls, simpleXMLNSDecl{prefix: "", uri: attr.Value})
				} else if attr.Name.Space == "xmlns" {
					decls = append(decls, simpleXMLNSDecl{prefix: attr.Name.Local, uri: attr.Value})
					if doc.ns == nil {
						doc.ns = map[string]string{}
					}
					if _, seen := doc.ns[attr.Name.Local]; !seen {
						doc.ns[attr.Name.Local] = attr.Value
					}
				}
			}
			scope := simpleXMLApplyDecls(scopes[len(scopes)-1], decls)
			prefix := t.Name.Space
			node := &simpleXMLNode{name: t.Name.Local, prefix: prefix, nsDecls: decls}
			if prefix != "" {
				node.space = scope[prefix]
			} else {
				node.space = scope[""]
			}
			for _, attr := range t.Attr {
				if attr.Name.Space == "" && attr.Name.Local == "xmlns" {
					continue
				}
				if attr.Name.Space == "xmlns" {
					continue
				}
				attrPrefix := attr.Name.Space
				attrSpace := ""
				if attrPrefix != "" {
					attrSpace = scope[attrPrefix]
				}
				node.attrs = append(node.attrs, simpleXMLAttr{name: attr.Name.Local, prefix: attrPrefix, space: attrSpace, value: attr.Value})
			}
			if len(stack) > 0 {
				parent := stack[len(stack)-1]
				node.parent = parent
				parent.children = append(parent.children, node)
				parent.content = append(parent.content, simpleXMLContent{kind: simpleXMLContentChild, node: node})
			} else if root == nil {
				node.root = true
				root = node
			}
			stack = append(stack, node)
			scopes = append(scopes, scope)
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
				scopes = scopes[:len(scopes)-1]
			}
		case xml.CharData:
			if len(stack) > 0 {
				appendSimpleXMLText(stack[len(stack)-1], string(t))
			}
		case xml.Comment:
			if len(stack) > 0 {
				n := stack[len(stack)-1]
				n.content = append(n.content, simpleXMLContent{kind: simpleXMLContentComment, text: string(t)})
			}
		case xml.ProcInst:
			if cdataTarget != "" && t.Target == cdataTarget && len(stack) > 0 {
				if raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(t.Inst))); err == nil {
					appendSimpleXMLCData(stack[len(stack)-1], normalizeSimpleXMLNewlines(string(raw)))
				}
			}
		}
	}
	if root == nil {
		return nil, nil, false
	}
	return root, doc, true
}

// phpxSimpleXMLObject builds a SimpleXMLElement object over a set.
func phpxSimpleXMLObject(rt *runner.Runtime, set *simpleXMLSet) any {
	return phpxSimpleXMLObjectAs(rt, "SimpleXMLElement", set)
}

// phpxSimpleXMLObjectOf builds an object of the receiver's class over a set.
func phpxSimpleXMLObjectOf(rt *runner.Runtime, from any, set *simpleXMLSet) any {
	return phpxSimpleXMLObjectAs(rt, simpleXMLClassOf(from), set)
}

// simpleXMLClassOf answers the SimpleXML class a value carries.
func simpleXMLClassOf(value any) string {
	if obj, ok := value.(*model.Object); ok && obj.Class != nil && obj.Class.Name == "SimpleXMLIterator" {
		return "SimpleXMLIterator"
	}
	return "SimpleXMLElement"
}

// phpxSimpleXMLObjectAs builds an object of the named class over a set.
func phpxSimpleXMLObjectAs(rt *runner.Runtime, class string, set *simpleXMLSet) any {
	value, err := rt.PhpxNewWithoutConstructor(class)
	if err != nil {
		return false
	}
	obj, ok := value.(*model.Object)
	if !ok {
		return false
	}
	obj.PhpxHost = set
	return obj
}

// simpleXMLMissingObject answers the empty element php answers for a child it
// does not hold, so a chain reads nothing rather than raising.
func simpleXMLMissingObject(rt *runner.Runtime, class string, from *simpleXMLSet) any {
	set := &simpleXMLSet{}
	if from != nil {
		set.doc = from.doc
	}
	return phpxSimpleXMLObjectAs(rt, class, set)
}

// simpleXMLFromDOM converts a DOM element into the SimpleXML tree.
func simpleXMLFromDOM(n *domNode) *simpleXMLNode {
	return simpleXMLFromDOMIn(n, simpleXMLBaseScope())
}

// simpleXMLFromDOMIn converts one DOM element under an inherited namespace
// scope, keeping the prefixes, declarations and mixed content in order.
func simpleXMLFromDOMIn(n *domNode, parentScope map[string]string) *simpleXMLNode {
	if n == nil || n.NodeType != 1 {
		return nil
	}
	raw := n.LocalName
	if raw == "" {
		raw = n.NodeName
	}
	prefix, local := simpleXMLSplitName(raw)
	if local == "" {
		local = raw
	}
	names := n.attrOrder
	if len(names) == 0 && len(n.Attrs) > 0 {
		names = make([]string, 0, len(n.Attrs))
		for name := range n.Attrs {
			names = append(names, name)
		}
		sort.Strings(names)
	}
	var decls []simpleXMLNSDecl
	for _, attrName := range names {
		value, ok := n.Attrs[attrName]
		if !ok {
			continue
		}
		if attrName == "xmlns" {
			decls = append(decls, simpleXMLNSDecl{prefix: "", uri: value})
		} else if strings.HasPrefix(attrName, "xmlns:") {
			decls = append(decls, simpleXMLNSDecl{prefix: attrName[len("xmlns:"):], uri: value})
		}
	}
	scope := simpleXMLApplyDecls(parentScope, decls)
	out := &simpleXMLNode{name: local, prefix: prefix, nsDecls: decls}
	if uri, ok := n.NamespaceURI.(string); ok && uri != "" {
		out.space = uri
	} else if prefix != "" {
		out.space = scope[prefix]
	} else {
		out.space = scope[""]
	}
	for _, attrName := range names {
		value, ok := n.Attrs[attrName]
		if !ok || attrName == "xmlns" || strings.HasPrefix(attrName, "xmlns:") {
			continue
		}
		attrPrefix, attrLocal := simpleXMLSplitName(attrName)
		if attrLocal == "" {
			attrLocal = attrName
		}
		attrSpace := ""
		if attrPrefix != "" {
			attrSpace = scope[attrPrefix]
		}
		out.attrs = append(out.attrs, simpleXMLAttr{name: attrLocal, prefix: attrPrefix, space: attrSpace, value: value})
	}
	for _, childValue := range n.ChildNodes {
		child := nodeOf(childValue)
		if child == nil {
			continue
		}
		switch child.NodeType {
		case 1:
			if converted := simpleXMLFromDOMIn(child, scope); converted != nil {
				converted.parent = out
				out.children = append(out.children, converted)
				out.content = append(out.content, simpleXMLContent{kind: simpleXMLContentChild, node: converted})
			}
		case 3:
			appendSimpleXMLText(out, child.NodeValue)
		case 4:
			appendSimpleXMLCData(out, child.NodeValue)
		case 8:
			out.content = append(out.content, simpleXMLContent{kind: simpleXMLContentComment, text: child.NodeValue})
		}
	}
	return out
}

// simpleXMLSetOf reads the set behind a wrapper, and answers false for another value.
func simpleXMLSetOf(value any) (*simpleXMLSet, bool) {
	obj, ok := value.(*model.Object)
	if !ok || obj == nil {
		return nil, false
	}
	set, ok := obj.PhpxHost.(*simpleXMLSet)
	return set, ok
}

// simpleXMLChildNodes answers the children named name, preferring the context
// element's own namespace when it has one.
func simpleXMLChildNodes(nodes []*simpleXMLNode, name string) []*simpleXMLNode {
	var same, anyName []*simpleXMLNode
	for _, n := range nodes {
		for _, c := range n.children {
			if c.name != name {
				continue
			}
			anyName = append(anyName, c)
			if c.space == n.space {
				same = append(same, c)
			}
		}
	}
	if len(same) > 0 {
		return same
	}
	return anyName
}

// simpleXMLText answers the text php's string cast reads: the direct text of
// the first element, or an attribute's value.
func simpleXMLText(set *simpleXMLSet) string {
	if set.attrMode {
		if len(set.attrs) > 0 {
			return set.attrs[0].value
		}
		return ""
	}
	if len(set.nodes) > 0 {
		return set.nodes[0].text
	}
	return ""
}

// simpleXMLNamespaceArg reads a children() or attributes() namespace argument:
// an empty value asks for the context's own namespace.
func simpleXMLNamespaceArg(set *simpleXMLSet, value any) string {
	if value == nil {
		return ""
	}
	name := strings.TrimSpace(phpval.String(value))
	if name == "" {
		return ""
	}
	if set != nil && set.doc != nil {
		if uri, ok := set.doc.ns[name]; ok {
			return uri
		}
	}
	return name
}

// simpleXMLAttributeNodes answers the attributes of the first element, in
// namespace want when one is named.
func simpleXMLAttributeNodes(nodes []*simpleXMLNode, want string) []simpleXMLAttr {
	var out []simpleXMLAttr
	for _, n := range nodes {
		for _, attr := range n.attrs {
			if want == "" && attr.space != "" {
				continue
			}
			if want != "" && attr.space != want {
				continue
			}
			out = append(out, attr)
		}
	}
	return out
}

// simpleXMLFirstAttrs answers every attribute of the first element.
func simpleXMLFirstAttrs(nodes []*simpleXMLNode) []simpleXMLAttr {
	if len(nodes) == 0 {
		return nil
	}
	return nodes[0].attrs
}

// simpleXMLAttributeIndex finds an attribute by local name.
func simpleXMLAttributeIndex(attrs []simpleXMLAttr, name string) int {
	for i, attr := range attrs {
		if attr.name == name {
			return i
		}
	}
	return -1
}

// simpleXMLAttributeValue answers an attribute's value, nil where it is absent.
func simpleXMLAttributeValue(attrs []simpleXMLAttr, name string) any {
	if i := simpleXMLAttributeIndex(attrs, name); i >= 0 {
		return attrs[i].value
	}
	return nil
}

// simpleXMLKeyString renders an offset the way php's attribute table keys it.
func simpleXMLKeyString(offset any) string {
	return phpval.String(offset)
}

// simpleXMLIndex reports whether an offset names an element position.
func simpleXMLIndex(offset any) (int64, bool) {
	switch v := offset.(type) {
	case int64:
		return v, true
	case int:
		return int64(v), true
	case float64:
		return int64(v), true
	case string:
		if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
			return n, true
		}
	}
	return 0, false
}

// writeSimpleXMLQName writes an element or attribute name with its prefix.
func writeSimpleXMLQName(b *strings.Builder, prefix, name string) {
	if prefix != "" {
		b.WriteString(prefix)
		b.WriteByte(':')
	}
	b.WriteString(name)
}

// writeSimpleXMLNode serialises one subtree as asXML() answers it. Namespace
// declarations precede the attributes, as libxml writes them, and the content
// is written in the order the document spelled it.
func writeSimpleXMLNode(b *strings.Builder, n *simpleXMLNode) {
	b.WriteByte('<')
	writeSimpleXMLQName(b, n.prefix, n.name)
	for _, decl := range n.nsDecls {
		b.WriteByte(' ')
		if decl.prefix == "" {
			b.WriteString("xmlns")
		} else {
			b.WriteString("xmlns:")
			b.WriteString(decl.prefix)
		}
		b.WriteString(`="`)
		b.WriteString(simpleXMLEscapeAttr(decl.uri))
		b.WriteByte('"')
	}
	for _, attr := range n.attrs {
		b.WriteByte(' ')
		writeSimpleXMLQName(b, attr.prefix, attr.name)
		b.WriteString(`="`)
		b.WriteString(simpleXMLEscapeAttr(attr.value))
		b.WriteByte('"')
	}
	if len(n.content) == 0 {
		b.WriteString("/>")
		return
	}
	b.WriteByte('>')
	for _, c := range n.content {
		switch c.kind {
		case simpleXMLContentText:
			b.WriteString(simpleXMLEscapeText(c.text))
		case simpleXMLContentComment:
			b.WriteString("<!--")
			b.WriteString(c.text)
			b.WriteString("-->")
		case simpleXMLContentCData:
			b.WriteString("<![CDATA[")
			b.WriteString(c.text)
			b.WriteString("]]>")
		case simpleXMLContentChild:
			writeSimpleXMLNode(b, c.node)
		}
	}
	b.WriteString("</")
	writeSimpleXMLQName(b, n.prefix, n.name)
	b.WriteByte('>')
}

// prepareSimpleXMLCData replaces every CDATA section with a processing
// instruction holding its base64 text, because encoding/xml reports a CDATA
// section and plain character data as the same xml.CharData token. The target
// is chosen to be absent from the document so a script's own instruction cannot
// collide with one the parser wrote. A document with no CDATA is returned as is.
func prepareSimpleXMLCData(data string) (string, string) {
	if !strings.Contains(data, "<![CDATA[") {
		return data, ""
	}
	target := "phpx-cdata"
	for strings.Contains(data, target) {
		target += "x"
	}
	var b strings.Builder
	b.Grow(len(data))
	for i := 0; i < len(data); {
		if data[i] != '<' {
			next := strings.IndexByte(data[i:], '<')
			if next < 0 {
				b.WriteString(data[i:])
				break
			}
			b.WriteString(data[i : i+next])
			i += next
			continue
		}
		switch {
		case strings.HasPrefix(data[i:], "<![CDATA["):
			end := strings.Index(data[i+9:], "]]>")
			if end < 0 {
				b.WriteString(data[i:])
				return b.String(), target
			}
			b.WriteString("<?")
			b.WriteString(target)
			b.WriteByte(' ')
			b.WriteString(base64.StdEncoding.EncodeToString([]byte(data[i+9 : i+9+end])))
			b.WriteString("?>")
			i += 9 + end + 3
		case strings.HasPrefix(data[i:], "<!--"):
			stop := simpleXMLSkipThrough(data, i+4, "-->")
			b.WriteString(data[i:stop])
			i = stop
		case strings.HasPrefix(data[i:], "<?"):
			stop := simpleXMLSkipThrough(data, i+2, "?>")
			b.WriteString(data[i:stop])
			i = stop
		case strings.HasPrefix(data[i:], "<!"):
			stop := simpleXMLSkipDecl(data, i)
			b.WriteString(data[i:stop])
			i = stop
		default:
			stop := simpleXMLSkipTag(data, i)
			b.WriteString(data[i:stop])
			i = stop
		}
	}
	return b.String(), target
}

// simpleXMLSkipThrough advances past the next terminator, or to the end.
func simpleXMLSkipThrough(data string, from int, term string) int {
	if end := strings.Index(data[from:], term); end >= 0 {
		return from + end + len(term)
	}
	return len(data)
}

// simpleXMLSkipDecl steps over a declaration such as <!DOCTYPE> with its
// internal subset, keeping quoted '>' characters inside it.
func simpleXMLSkipDecl(data string, i int) int {
	depth := 0
	quote := byte(0)
	for j := i + 2; j < len(data); j++ {
		c := data[j]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case '[':
			depth++
		case ']':
			if depth > 0 {
				depth--
			}
		case '>':
			if depth == 0 {
				return j + 1
			}
		}
	}
	return len(data)
}

// simpleXMLSkipTag steps over a start, end or empty tag, keeping a '>' inside
// a quoted attribute value.
func simpleXMLSkipTag(data string, i int) int {
	quote := byte(0)
	for j := i + 1; j < len(data); j++ {
		c := data[j]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case '>':
			return j + 1
		}
	}
	return len(data)
}

// normalizeSimpleXMLNewlines applies XML's line-ending normalization to CDATA
// bytes that were carried out of the decoder's reach.
func normalizeSimpleXMLNewlines(s string) string {
	if !strings.ContainsRune(s, '\r') {
		return s
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

// simpleXMLEscapeText writes character data the way libxml does.
func simpleXMLEscapeText(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

// simpleXMLEscapeAttr writes an attribute value the way libxml does.
func simpleXMLEscapeAttr(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}

// readSimpleXMLFile reads the document simplexml_load_file names.
func readSimpleXMLFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// simpleXMLLookup maps a prefix through the document's registry, and reports
// whether an unprefixed name is in no namespace.
func simpleXMLLookup(set *simpleXMLSet, prefix string) (string, bool) {
	if prefix == "" {
		return "", true
	}
	if set == nil || set.doc == nil {
		return "", false
	}
	uri, ok := set.doc.ns[prefix]
	return uri, ok
}

// simpleXMLXPathAll evaluates the path from each element of the set and
// answers the result array. A step walks children or descendants, filters by
// name and namespace, and applies attribute, text and positional predicates.
func simpleXMLXPathAll(rt *runner.Runtime, from any, set *simpleXMLSet, path string) (*model.Array, bool) {
	result := model.NewArray()
	if set == nil || set.attrMode || len(set.nodes) == 0 {
		return result, true
	}
	steps, ok := simpleXMLPathSteps(path)
	if !ok {
		return nil, false
	}
	current := set.nodes
	for _, step := range steps {
		uri, known := simpleXMLLookup(set, step.prefix)
		if !known {
			return nil, false
		}
		if step.attr {
			for _, n := range current {
				for _, attr := range n.attrs {
					if step.name != "*" && attr.name != step.name {
						continue
					}
					if step.name != "*" && attr.space != uri {
						continue
					}
					result.Append(phpxSimpleXMLObjectOf(rt, from, &simpleXMLSet{doc: set.doc, attrs: []simpleXMLAttr{attr}, attrMode: true}))
				}
			}
			return result, true
		}
		var next []*simpleXMLNode
		for _, n := range current {
			var candidates []*simpleXMLNode
			if step.desc {
				candidates = simpleXMLDescendants(n, false)
			} else {
				candidates = n.children
			}
			if simpleXMLStepPositional(step) {
				groups := map[*simpleXMLNode][]*simpleXMLNode{}
				var order []*simpleXMLNode
				for _, c := range candidates {
					if !simpleXMLStepNameMatches(c, step, uri) {
						continue
					}
					group := c.parent
					if !step.desc {
						group = n
					}
					if _, seen := groups[group]; !seen {
						order = append(order, group)
					}
					groups[group] = append(groups[group], c)
				}
				for _, group := range order {
					matched := groups[group]
					for _, pred := range step.preds {
						switch pred.kind {
						case predPosition:
							if pred.pos >= 1 && pred.pos <= len(matched) {
								matched = matched[pred.pos-1 : pred.pos]
							} else {
								matched = nil
							}
						case predLast:
							if len(matched) > 0 {
								matched = matched[len(matched)-1:]
							}
						}
					}
					for _, c := range matched {
						if simpleXMLPredicatesMatch(c, step.preds) {
							next = append(next, c)
						}
					}
				}
				continue
			}
			for _, c := range candidates {
				if !simpleXMLStepNameMatches(c, step, uri) {
					continue
				}
				if !simpleXMLPredicatesMatch(c, step.preds) {
					continue
				}
				next = append(next, c)
			}
		}
		current = next
		if len(current) == 0 {
			break
		}
	}
	for _, n := range current {
		result.Append(phpxSimpleXMLObjectOf(rt, from, &simpleXMLSet{doc: set.doc, nodes: []*simpleXMLNode{n}, childIter: true}))
	}
	return result, true
}

// simpleXMLDescendants walks every element under n, optionally including it.
func simpleXMLDescendants(n *simpleXMLNode, self bool) []*simpleXMLNode {
	var out []*simpleXMLNode
	if self {
		out = append(out, n)
	}
	var walk func(*simpleXMLNode)
	walk = func(cur *simpleXMLNode) {
		for _, c := range cur.children {
			out = append(out, c)
			walk(c)
		}
	}
	walk(n)
	return out
}

// simpleXMLPredicateKind is what one xpath predicate tests.
type simpleXMLPredicateKind int

const (
	predAttrEq simpleXMLPredicateKind = iota + 1
	predAttrExists
	predNotAttr
	predNotAttrEq
	predPosition
	predLast
	predTextEq
)

// simpleXMLPredicate is one parsed predicate.
type simpleXMLPredicate struct {
	kind simpleXMLPredicateKind
	key  string
	val  string
	pos  int
}

// simpleXMLPathStep is one step of an xpath expression.
type simpleXMLPathStep struct {
	prefix string
	name   string
	attr   bool
	desc   bool
	preds  []simpleXMLPredicate
}

// simpleXMLPathSteps splits an expression into steps, keeping whether each
// step walks children or descendants.
func simpleXMLPathSteps(path string) ([]simpleXMLPathStep, bool) {
	path = strings.TrimSpace(path)
	if strings.HasPrefix(path, ".//") {
		path = path[1:]
	}
	var steps []simpleXMLPathStep
	depth := 0
	start := 0
	desc := false
	add := func(raw string) bool {
		raw = strings.TrimSpace(raw)
		if raw == "" || raw == "." {
			return true
		}
		step, ok := simpleXMLParseStep(raw, desc)
		if !ok {
			return false
		}
		desc = false
		steps = append(steps, step)
		return true
	}
	for i := 0; i < len(path); i++ {
		switch path[i] {
		case '[':
			depth++
		case ']':
			if depth > 0 {
				depth--
			}
		case '/':
			if depth != 0 {
				continue
			}
			if !add(path[start:i]) {
				return nil, false
			}
			if i+1 < len(path) && path[i+1] == '/' {
				desc = true
				i++
			}
			start = i + 1
		}
	}
	if !add(path[start:]) {
		return nil, false
	}
	if len(steps) == 0 {
		return nil, false
	}
	return steps, true
}

// simpleXMLParseStep reads a name and its bracket predicates.
func simpleXMLParseStep(raw string, desc bool) (simpleXMLPathStep, bool) {
	step := simpleXMLPathStep{desc: desc}
	if open := strings.IndexByte(raw, '['); open >= 0 {
		name := raw[:open]
		rest := strings.TrimSpace(raw[open:])
		for strings.HasPrefix(rest, "[") {
			end := simpleXMLCloseBracket(rest)
			if end < 0 {
				return step, false
			}
			pred, ok := simpleXMLParsePredicate(rest[1:end])
			if !ok {
				return step, false
			}
			step.preds = append(step.preds, pred)
			rest = strings.TrimSpace(rest[end+1:])
		}
		if rest != "" {
			return step, false
		}
		raw = name
	}
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "@") {
		step.attr = true
		raw = raw[1:]
	}
	if raw == "" {
		return step, false
	}
	if raw == "*" {
		step.name = "*"
	} else {
		step.prefix, step.name = simpleXMLSplitName(raw)
	}
	return step, true
}

// simpleXMLCloseBracket answers the closing bracket of the first predicate.
func simpleXMLCloseBracket(raw string) int {
	depth := 0
	for i := 0; i < len(raw); i++ {
		switch raw[i] {
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// simpleXMLParsePredicate reads one predicate body.
func simpleXMLParsePredicate(body string) (simpleXMLPredicate, bool) {
	body = strings.TrimSpace(body)
	if strings.HasPrefix(body, "not(") && strings.HasSuffix(body, ")") {
		inner := strings.TrimSpace(body[4 : len(body)-1])
		if strings.HasPrefix(inner, "@") {
			rest := strings.TrimSpace(inner[1:])
			if eq := strings.IndexByte(rest, '='); eq >= 0 {
				return simpleXMLPredicate{kind: predNotAttrEq, key: simpleXMLAttrLocal(strings.TrimSpace(rest[:eq])), val: simpleXMLPredicateValue(rest[eq+1:])}, true
			}
			return simpleXMLPredicate{kind: predNotAttr, key: simpleXMLAttrLocal(rest)}, true
		}
		return simpleXMLPredicate{}, false
	}
	if strings.HasPrefix(body, "@") {
		rest := strings.TrimSpace(body[1:])
		if eq := strings.IndexByte(rest, '='); eq >= 0 {
			return simpleXMLPredicate{kind: predAttrEq, key: simpleXMLAttrLocal(strings.TrimSpace(rest[:eq])), val: simpleXMLPredicateValue(rest[eq+1:])}, true
		}
		return simpleXMLPredicate{kind: predAttrExists, key: simpleXMLAttrLocal(rest)}, true
	}
	if body == "last()" {
		return simpleXMLPredicate{kind: predLast}, true
	}
	if strings.HasPrefix(body, "position()") {
		rest := strings.TrimSpace(strings.TrimPrefix(body, "position()"))
		rest = strings.TrimPrefix(rest, "=")
		if n, err := strconv.Atoi(strings.TrimSpace(rest)); err == nil {
			return simpleXMLPredicate{kind: predPosition, pos: n}, true
		}
		return simpleXMLPredicate{}, false
	}
	if n, err := strconv.Atoi(body); err == nil {
		return simpleXMLPredicate{kind: predPosition, pos: n}, true
	}
	if strings.HasPrefix(body, "text()") {
		rest := strings.TrimSpace(strings.TrimPrefix(body, "text()"))
		rest = strings.TrimPrefix(rest, "=")
		return simpleXMLPredicate{kind: predTextEq, val: simpleXMLPredicateValue(rest)}, true
	}
	if strings.HasPrefix(body, ".") {
		if eq := strings.IndexByte(body, '='); eq >= 0 {
			return simpleXMLPredicate{kind: predTextEq, val: simpleXMLPredicateValue(body[eq+1:])}, true
		}
	}
	return simpleXMLPredicate{}, false
}

// simpleXMLStepPositional reports whether a step carries a positional predicate.
func simpleXMLStepPositional(step simpleXMLPathStep) bool {
	for _, pred := range step.preds {
		if pred.kind == predPosition || pred.kind == predLast {
			return true
		}
	}
	return false
}

// simpleXMLStepNameMatches answers whether a node matches a step's name.
func simpleXMLStepNameMatches(n *simpleXMLNode, step simpleXMLPathStep, uri string) bool {
	if step.name == "*" {
		if step.prefix == "" {
			return n.space == ""
		}
		return n.space == uri
	}
	return n.name == step.name && n.space == uri
}

// simpleXMLPredicatesMatch answers every non-positional predicate of a step.
func simpleXMLPredicatesMatch(n *simpleXMLNode, preds []simpleXMLPredicate) bool {
	for _, pred := range preds {
		if pred.kind == predPosition || pred.kind == predLast {
			continue
		}
		if !simpleXMLPredicateMatches(n, pred) {
			return false
		}
	}
	return true
}

// simpleXMLPredicateMatches answers one predicate against an element.
func simpleXMLPredicateMatches(n *simpleXMLNode, pred simpleXMLPredicate) bool {
	switch pred.kind {
	case predAttrEq:
		value, ok := simpleXMLNodeAttr(n, pred.key)
		return ok && value == pred.val
	case predAttrExists:
		_, ok := simpleXMLNodeAttr(n, pred.key)
		return ok
	case predNotAttr:
		_, ok := simpleXMLNodeAttr(n, pred.key)
		return !ok
	case predNotAttrEq:
		value, ok := simpleXMLNodeAttr(n, pred.key)
		return !ok || value != pred.val
	case predTextEq:
		return n.text == pred.val
	}
	return true
}

// simpleXMLNodeAttr answers an element attribute by local name.
func simpleXMLNodeAttr(n *simpleXMLNode, name string) (string, bool) {
	name = simpleXMLAttrLocal(name)
	for _, attr := range n.attrs {
		if attr.name == name {
			return attr.value, true
		}
	}
	return "", false
}

// simpleXMLSplitName splits a prefix:name step.
func simpleXMLSplitName(raw string) (string, string) {
	if i := strings.IndexByte(raw, ':'); i >= 0 {
		return raw[:i], raw[i+1:]
	}
	return "", raw
}

// simpleXMLAttrLocal answers the local name of an attribute step.
func simpleXMLAttrLocal(raw string) string {
	_, name := simpleXMLSplitName(raw)
	return name
}

// simpleXMLPredicateValue strips the quotes around a predicate value.
func simpleXMLPredicateValue(raw string) string {
	raw = strings.TrimSpace(raw)
	if len(raw) >= 2 && (raw[0] == '\'' || raw[0] == '"') && raw[len(raw)-1] == raw[0] {
		return raw[1 : len(raw)-1]
	}
	return raw
}
