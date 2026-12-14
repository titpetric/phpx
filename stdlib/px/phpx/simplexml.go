//go:build phpx

package phpx

import (
	"encoding/xml"
	"io"
	"os"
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
class SimpleXMLElement implements IteratorAggregate, Countable, ArrayAccess, Stringable {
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
    public function asXML($filename = null) { return phpx_simplexml_as_xml($this); }
    public function addChild(string $name, $value = null, $ns = null) { return phpx_simplexml_add_child($this, $name, $value === null ? '' : (string) $value, $ns); }
    public function addAttribute(string $name, $value = null, $ns = null) { phpx_simplexml_add_attribute($this, $name, (string) $value, $ns); }
    public function count(): int { return phpx_simplexml_count($this); }
    public function getIterator(): Iterator { return new ArrayIterator(phpx_simplexml_list($this)); }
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
		return phpxSimpleXMLObject(rt, &simpleXMLSet{doc: doc, nodes: []*simpleXMLNode{root}})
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
		return phpxSimpleXMLObject(rt, &simpleXMLSet{doc: doc, nodes: []*simpleXMLNode{root}})
	})
	// phpx_simplexml_init sets the parsed document on a constructor instance.
	rt.RegisterFunc("phpx_simplexml_init", func(obj *model.Object, data string, ns string, _ bool) bool {
		root, doc, ok := parseSimpleXML(data)
		if !ok {
			return false
		}
		obj.PhpxHost = &simpleXMLSet{doc: doc, nodes: []*simpleXMLNode{root}, nsParam: ns}
		return true
	})
	// phpx_simplexml_child reads a child element, or an attribute in attribute mode.
	rt.RegisterFunc("phpx_simplexml_child", func(value any, name string) any {
		set, ok := simpleXMLSetOf(value)
		if !ok {
			return simpleXMLMissingObject(rt, set)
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
			return simpleXMLMissingObject(rt, set)
		}
		return phpxSimpleXMLObject(rt, &simpleXMLSet{doc: set.doc, nodes: nodes})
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
			return simpleXMLMissingObject(rt, set)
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
		return phpxSimpleXMLObject(rt, &simpleXMLSet{doc: set.doc, nodes: nodes, view: view})
	})
	// phpx_simplexml_attributes lists the attributes in a namespace.
	rt.RegisterFunc("phpx_simplexml_attributes", func(value any, ns any) any {
		set, ok := simpleXMLSetOf(value)
		if !ok {
			return simpleXMLMissingObject(rt, nil)
		}
		given := simpleXMLNamespaceArg(set, ns)
		attrs := simpleXMLAttributeNodes(set.nodes, given)
		return phpxSimpleXMLObject(rt, &simpleXMLSet{doc: set.doc, attrs: attrs, attrMode: true})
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
			return phpxSimpleXMLObject(rt, &simpleXMLSet{doc: set.doc, nodes: []*simpleXMLNode{set.nodes[index]}})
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
	// phpx_simplexml_count counts the children, as php's count does.
	rt.RegisterFunc("phpx_simplexml_count", func(value any) int64 {
		set, ok := simpleXMLSetOf(value)
		if !ok {
			return 0
		}
		if set.attrMode {
			return int64(len(set.attrs))
		}
		if len(set.nodes) != 1 {
			return int64(len(set.nodes))
		}
		// php counts the children of a lone element, and one for a element
		// with none; the document element counts its children alone.
		n := set.nodes[0]
		if n.root {
			return int64(len(n.children))
		}
		if len(n.children) == 0 {
			return 1
		}
		return int64(len(n.children))
	})
	// phpx_simplexml_list builds the array foreach walks.
	rt.RegisterFunc("phpx_simplexml_list", func(value any) *model.Array {
		set, ok := simpleXMLSetOf(value)
		if !ok {
			return model.NewArray()
		}
		out := model.NewArraySize(set.Len())
		if set.attrMode {
			for _, attr := range set.attrs {
				out.Append(phpxSimpleXMLObject(rt, &simpleXMLSet{doc: set.doc, attrs: []simpleXMLAttr{attr}, attrMode: true}))
			}
			return out
		}
		for _, n := range set.nodes {
			out.Append(phpxSimpleXMLObject(rt, &simpleXMLSet{doc: set.doc, nodes: []*simpleXMLNode{n}}))
		}
		return out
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
	// phpx_simplexml_as_xml writes an element or attribute back as XML.
	rt.RegisterFunc("phpx_simplexml_as_xml", func(value any) any {
		set, ok := simpleXMLSetOf(value)
		if !ok {
			return false
		}
		if set.attrMode {
			if len(set.attrs) > 0 {
				return set.attrs[0].value
			}
			return ""
		}
		var b strings.Builder
		for _, n := range set.nodes {
			writeSimpleXMLNode(&b, n)
		}
		return b.String()
	})
	// phpx_simplexml_add_child appends a child element.
	rt.RegisterFunc("phpx_simplexml_add_child", func(value any, name, text string, ns any) any {
		set, ok := simpleXMLSetOf(value)
		if !ok || len(set.nodes) == 0 {
			return simpleXMLMissingObject(rt, set)
		}
		parent := set.nodes[0]
		node := &simpleXMLNode{name: name, space: parent.space, text: text, parent: parent}
		parent.children = append(parent.children, node)
		return phpxSimpleXMLObject(rt, &simpleXMLSet{doc: set.doc, nodes: []*simpleXMLNode{node}})
	})
	// phpx_simplexml_add_attribute appends an attribute.
	rt.RegisterFunc("phpx_simplexml_add_attribute", func(value any, name, text string, ns any) bool {
		set, ok := simpleXMLSetOf(value)
		if !ok || len(set.nodes) == 0 {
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
		out, ok := simpleXMLXPathAll(rt, set, path)
		if !ok {
			return false
		}
		return out
	})
}

// simpleXMLNode is one element of the parsed tree.
type simpleXMLNode struct {
	root     bool
	name     string
	space    string
	attrs    []simpleXMLAttr
	children []*simpleXMLNode
	text     string
	parent   *simpleXMLNode
}

// simpleXMLAttr is one attribute, its namespace kept for the prefixed read.
type simpleXMLAttr struct {
	name  string
	space string
	value string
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
	dec := xml.NewDecoder(strings.NewReader(data))
	dec.Strict = true
	doc := &simpleXMLDoc{}
	var root *simpleXMLNode
	stack := []*simpleXMLNode{}
	for {
		token, err := dec.Token()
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
			node := &simpleXMLNode{name: t.Name.Local, space: t.Name.Space}
			for _, attr := range t.Attr {
				if attr.Name.Local == "xmlns" || attr.Name.Space == "xmlns" {
					continue
				}
				node.attrs = append(node.attrs, simpleXMLAttr{name: attr.Name.Local, space: attr.Name.Space, value: attr.Value})
			}
			if len(stack) > 0 {
				parent := stack[len(stack)-1]
				node.parent = parent
				parent.children = append(parent.children, node)
			} else if root == nil {
				node.root = true
				root = node
			}
			stack = append(stack, node)
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].text += string(t)
			}
		}
	}
	if root == nil {
		return nil, nil, false
	}
	return root, doc, true
}

// phpxSimpleXMLObject builds the script object over a set.
func phpxSimpleXMLObject(rt *runner.Runtime, set *simpleXMLSet) any {
	value, err := rt.PhpxNewWithoutConstructor("SimpleXMLElement")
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
func simpleXMLMissingObject(rt *runner.Runtime, from *simpleXMLSet) any {
	set := &simpleXMLSet{}
	if from != nil {
		set.doc = from.doc
	}
	return phpxSimpleXMLObject(rt, set)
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

// writeSimpleXMLNode serialises one subtree as asXML() answers it.
func writeSimpleXMLNode(b *strings.Builder, n *simpleXMLNode) {
	b.WriteByte('<')
	b.WriteString(n.name)
	for _, attr := range n.attrs {
		b.WriteByte(' ')
		b.WriteString(attr.name)
		b.WriteString(`="`)
		b.WriteString(simpleXMLEscape(attr.value))
		b.WriteByte('"')
	}
	if len(n.children) == 0 && n.text == "" {
		b.WriteString("/>")
		return
	}
	b.WriteByte('>')
	b.WriteString(simpleXMLEscape(n.text))
	for _, c := range n.children {
		writeSimpleXMLNode(b, c)
	}
	b.WriteString("</")
	b.WriteString(n.name)
	b.WriteByte('>')
}

// simpleXMLEscape writes text and attribute values the way libxml does.
func simpleXMLEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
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
// answers the result array. The form the reader uses is a chain of child
// steps, a descendant step, an attribute step and an attribute predicate.
func simpleXMLXPathAll(rt *runner.Runtime, set *simpleXMLSet, path string) (*model.Array, bool) {
	result := model.NewArray()
	if set == nil || set.attrMode || len(set.nodes) == 0 {
		return result, true
	}
	steps, descendant, ok := simpleXMLPathSteps(path)
	if !ok {
		return nil, false
	}
	current := set.nodes
	for i, step := range steps {
		if step.attr {
			for _, n := range current {
				for _, attr := range n.attrs {
					if attr.name != step.name {
						continue
					}
					uri, known := simpleXMLLookup(set, step.prefix)
					if !known || attr.space != uri {
						continue
					}
					result.Append(phpxSimpleXMLObject(rt, &simpleXMLSet{doc: set.doc, attrs: []simpleXMLAttr{attr}, attrMode: true}))
				}
			}
			return result, true
		}
		var next []*simpleXMLNode
		for _, n := range current {
			candidates := n.children
			if i == 0 && descendant {
				candidates = simpleXMLDescendants(n, false)
			} else if i == 0 && !descendant {
				candidates = n.children
			}
			uri, known := simpleXMLLookup(set, step.prefix)
			if !known {
				return nil, false
			}
			for _, c := range candidates {
				if c.name != step.name {
					continue
				}
				if c.space != uri {
					continue
				}
				if !simpleXMLPredicateMatches(c, step) {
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
		result.Append(phpxSimpleXMLObject(rt, &simpleXMLSet{doc: set.doc, nodes: []*simpleXMLNode{n}}))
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

// simpleXMLPathStep is one step of an xpath expression.
type simpleXMLPathStep struct {
	prefix  string
	name    string
	attr    bool
	predKey string
	predVal string
	hasPred bool
}

// simpleXMLPathSteps splits the expression the reader writes into steps.
func simpleXMLPathSteps(path string) ([]simpleXMLPathStep, bool, bool) {
	path = strings.TrimSpace(path)
	descendant := false
	if strings.HasPrefix(path, ".//") || strings.HasPrefix(path, "//") {
		descendant = true
		path = strings.TrimPrefix(path, ".")
		path = strings.TrimPrefix(path, "/")
	} else if strings.HasPrefix(path, "./") {
		path = path[2:]
	} else if strings.HasPrefix(path, "/") {
		path = path[1:]
	}
	if path == "" {
		return nil, false, false
	}
	var steps []simpleXMLPathStep
	for _, raw := range simpleXMLSplitPath(path) {
		raw = strings.TrimSpace(raw)
		if raw == "" || raw == "." {
			continue
		}
		step := simpleXMLPathStep{}
		if strings.HasPrefix(raw, "@") {
			step.attr = true
			raw = raw[1:]
		}
		if open := strings.IndexByte(raw, '['); open >= 0 && strings.HasSuffix(raw, "]") {
			body := raw[open+1 : len(raw)-1]
			raw = raw[:open]
			if strings.HasPrefix(body, "@") && strings.Contains(body, "=") {
				eq := strings.IndexByte(body, '=')
				step.predKey = simpleXMLAttrLocal(body[1:eq])
				step.predVal = simpleXMLPredicateValue(body[eq+1:])
				step.hasPred = true
			}
		}
		if raw == "*" {
			step.name = "*"
		} else {
			step.prefix, step.name = simpleXMLSplitName(raw)
		}
		steps = append(steps, step)
	}
	if len(steps) == 0 {
		return nil, false, false
	}
	return steps, descendant, true
}

// simpleXMLSplitPath splits an expression on the steps a predicate does not hold.
func simpleXMLSplitPath(path string) []string {
	var out []string
	depth := 0
	start := 0
	for i := 0; i < len(path); i++ {
		switch path[i] {
		case '[':
			depth++
		case ']':
			if depth > 0 {
				depth--
			}
		case '/':
			if depth == 0 {
				out = append(out, path[start:i])
				start = i + 1
			}
		}
	}
	out = append(out, path[start:])
	return out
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

// simpleXMLPredicateMatches answers whether the step's attribute predicate holds.
func simpleXMLPredicateMatches(n *simpleXMLNode, step simpleXMLPathStep) bool {
	if !step.hasPred {
		return true
	}
	for _, attr := range n.attrs {
		if attr.name == step.predKey && attr.value == step.predVal {
			return true
		}
	}
	return false
}
