//go:build phpx

package phpx

import (
	"sort"
	"strings"

	"github.com/titpetric/phpx/runner"
)

// The DOM subset the console renderer reads. Laravel builds every console
// component as an HTML string and Termwind parses it with DOMDocument to walk
// the nodes; no script here parses XML, runs XPath or edits a document, so the
// binding holds the parse, the traversal and the serialisation that renderer
// calls and nothing else. The types answer `instanceof` by name, which is how
// the renderer tells a text node from an element.

func init() {
	runner.RegisterArea(`Runtime\PX\DOM`, registerPhpxDOM)
}

// registerPhpxDOM installs the node classes and the constants the parse reads.
func registerPhpxDOM(rt *runner.Runtime) {
	for name, value := range map[string]int64{
		"LIBXML_NOERROR": 32, "LIBXML_COMPACT": 65536, "LIBXML_HTML_NODEFDTD": 4,
		"LIBXML_NOBLANKS": 256, "LIBXML_NOXMLDECL": 2, "LIBXML_HTML_NOIMPLIED": 8192,
		"XML_ELEMENT_NODE": 1, "XML_TEXT_NODE": 3, "XML_COMMENT_NODE": 8,
		"XML_DOCUMENT_NODE": 9, "XML_HTML_DOCUMENT_NODE": 13,
		"XML_ATTRIBUTE_NODE": 2, "XML_CDATA_SECTION_NODE": 4, "XML_PI_NODE": 7,
		"XML_ENTITY_REF_NODE": 5, "XML_ENTITY_NODE": 6, "XML_DOCUMENT_TYPE_NODE": 10,
		"XML_DOCUMENT_FRAG_NODE": 11, "XML_NOTATION_NODE": 12, "XML_DTD_NODE": 14,
		"LIBXML_NONET": 2048, "LIBXML_NOCDATA": 16384, "LIBXML_NOENT": 2,
		"LIBXML_NOWARNING": 64, "LIBXML_NOEMPTYTAG": 4,
	} {
		rt.SetConst(name, value)
	}
	// php's constructor takes the version and encoding of the declaration and
	// the HTML parse ignores both; two parameters cut the call at the arity
	// php cuts it at, and the runtime zero-pads a call that passes none.
	rt.RegisterConstructor("DOMDocument", func(version, encoding any) *DOMDocument { return newDOMDocument() })
	rt.RegisterConstructor("DOMElement", func(name string, value ...string) *DOMElement {
		return newDOMElement(name, firstString(value))
	})
	rt.RegisterConstructor("DOMText", func(value string) *DOMText { return newDOMText(value) })
	rt.RegisterConstructor("DOMComment", func(value string) *DOMComment { return newDOMComment(value) })
	// The HTML5 parser builds the document it parses into through this
	// factory: `new DOMImplementation`, a doctype, then the document.
	rt.RegisterConstructor("DOMImplementation", func() *DOMImplementation { return &DOMImplementation{} })
	// The class queries the document the caller parsed; PHP 8.4's Dom\XPath
	// is the same query class beside the Dom\HTMLDocument parser.
	xpath := func(document *DOMDocument) *DOMXPath {
		return &DOMXPath{Document: document}
	}
	rt.RegisterConstructor("DOMXPath", xpath)
	rt.RegisterConstructor(`Dom\XPath`, xpath)
	registerDomHTML5(rt)
}

// DOMImplementation is `new DOMImplementation`, the factory a caller builds a
// document with when it holds no DOMDocument yet: the HTML5 parser Dompdf
// calls does exactly that.
type DOMImplementation struct{}

// CreateDocumentType builds the doctype node the document carries. php keeps
// the public and system ids; the parse and serialisation here read the name.
func (*DOMImplementation) CreateDocumentType(name string, _ ...string) *DOMDocumentType {
	d := &DOMDocumentType{}
	d.NodeName = name
	d.Name = name
	d.NodeType = 10
	d.ChildNodes = &DOMNodeList{}
	d.self = d
	return d
}

// CreateDocument builds a document holding the doctype and, when a qualified
// name is given, the document element. php answers a document with no root
// element for an empty name, which is what the HTML5 parser passes.
func (*DOMImplementation) CreateDocument(_ any, qualifiedName string, doctype any) *DOMDocument {
	d := newDOMDocument()
	d.root = &domNode{NodeName: "#document", NodeType: 9}
	d.root.self = d
	if dt, ok := doctype.(*DOMDocumentType); ok && dt != nil {
		dt.OwnerDocument = d
		dt.parent = d.root
		d.root.children = append(d.root.children, dt)
		d.docType = "<!DOCTYPE " + dt.Name + ">"
		d.htmlDoc = true
	}
	if qualifiedName != "" {
		el := d.CreateElement(qualifiedName)
		d.AppendChild(el)
	}
	d.syncChildren()
	return d
}

// DOMDocumentType is the doctype node `createDocumentType` answers.
type DOMDocumentType struct {
	domNode
	Name           string
	PublicID       string
	SystemID       string
	InternalSubset string
}

// DOMDocument is `new DOMDocument` and the tree the parse builds.
type DOMDocument struct {
	DocumentElement *DOMElement
	// The flags a caller writes before or after a parse. The binding keeps
	// them as fields so php's `$document->preserveWhiteSpace = false` is a
	// write and not a refused property; the parse already drops whitespace,
	// which is what the flag asks for.
	PreserveWhiteSpace bool
	FormatOutput       bool
	ValidateOnParse    bool
	SubstituteEntities bool
	ResolveExternals   bool
	// DocumentURI is writable, as php's DOMDocument property is; phpunit's
	// XML loader names the file it parses this way. It reads NULL until set.
	DocumentURI any
	// Encoding is writable as php's property is; the HTML5 parser Dompdf
	// calls sets it on the document it built.
	Encoding any
	// ChildNodes is the document's children, the list php's serialiser walks;
	// root is the same tree in the shape the XPath walk and the parse use.
	ChildNodes *DOMNodeList
	// TextContent is php's document textContent: the text of the whole tree.
	TextContent string
	root        *domNode
	// htmlDoc marks a document LoadHTML built, which SaveHTML serialises with
	// the doctype and the html element php's parse gives it. docType is the
	// doctype line the serialisation writes, "" when the parse read none and
	// LIBXML_HTML_NODEFDTD asked it to add none.
	htmlDoc bool
	docType string
}

// DOMElement is one element node.
type DOMElement struct{ domNode }

// DOMText is one text node.
type DOMText struct{ domNode }

// DOMComment is one comment node.
type DOMComment struct{ domNode }

// DOMProcessingInstruction is the `<?xml ...>` a caller writes ahead of the
// markup. php's HTML parse ends it at `>`, so the data keeps a `?` the source
// spelled and the serialisation writes it back unchanged.
type DOMProcessingInstruction struct {
	domNode
	Target string
}

// DOMDocumentFragment is what createDocumentFragment answers: a container of
// nodes with no element of its own.
type DOMDocumentFragment struct{ domNode }

// DOMCdataSection is a CDATA node; php's HTML5 parser emits one for the text
// of a script or style element.
type DOMCdataSection struct{ domNode }

// DOMAttr is one attribute, as attributes->item answers it: a reader walks
// the list and compares name against the one it wants.
type DOMAttr struct {
	Name         string
	LocalName    string
	NodeName     string
	NamespaceURI any
	OwnerElement any
	Value        string
	NodeValue    string
	NodeType     int64
}

func newDOMAttr(name, value string) *DOMAttr {
	return &DOMAttr{Name: name, LocalName: name, NodeName: name, Value: value, NodeValue: value, NodeType: 2}
}

// setAttr writes an attribute, keeping the order the document spelled the
// names in for the list php exposes.
func (n *domNode) setAttr(name, value string) {
	if n.Attrs == nil {
		n.Attrs = map[string]string{}
	}
	if _, exists := n.Attrs[name]; !exists {
		n.attrOrder = append(n.attrOrder, name)
	}
	n.Attrs[name] = value
	// The attribute list is a property a serializer reads right after a
	// setAttribute, so it is rebuilt with the map.
	n.syncAttributes()
}

// attrNames answers the element's attribute names in document order: the
// order setAttr recorded, then any name it holds without an order entry (a
// node a binding built straight into Attrs), sorted so the output is stable.
// setAttr is the only writer and nothing removes an attribute, so the two
// lengths agree in the common case and the recorded order is returned as it
// stands, with no allocation.
func (n *domNode) attrNames() []string {
	if len(n.attrOrder) == len(n.Attrs) {
		return n.attrOrder
	}
	names := make([]string, 0, len(n.Attrs))
	seen := make(map[string]bool, len(n.Attrs))
	for _, name := range n.attrOrder {
		if _, ok := n.Attrs[name]; ok && !seen[name] {
			names = append(names, name)
			seen[name] = true
		}
	}
	rest := make([]string, 0, len(n.Attrs)-len(names))
	for name := range n.Attrs {
		if !seen[name] {
			rest = append(rest, name)
		}
	}
	sort.Strings(rest)
	return append(names, rest...)
}

// syncAttributes answers the attribute list of the element as php's
// attributes property does, one entry per attribute in document order.
func (n *domNode) syncAttributes() {
	names := n.attrNames()
	items := make([]any, len(names))
	for i, name := range names {
		items[i] = newDOMAttr(name, n.Attrs[name])
	}
	n.Attributes = &DOMNodeList{Length: int64(len(items)), items: items}
}

// DOMNodeList is the list getElementsByTagName answers.
type DOMNodeList struct {
	Length int64
	items  []any
	// pos is the foreach cursor, which Rewind resets.
	pos int
}

// Item answers the node at position i, or nil past the end.
func (l *DOMNodeList) Item(i int64) any {
	if l == nil || i < 0 || int(i) >= len(l.items) {
		return nil
	}
	return l.items[i]
}

// domNode carries the fields every node class shares. The exported names are
// the php properties, matched case-insensitively by the runtime's reader.
type domNode struct {
	NodeName  string
	NodeType  int64
	NodeValue string
	// Data is the character data of a text, comment, CDATA or processing
	// instruction node, the name php exposes for it beside nodeValue.
	Data string
	// LocalName and NamespaceURI are php's properties on an element. An
	// HTML element parsed with no namespace answers NULL for the namespace.
	LocalName       string
	NamespaceURI    any
	children        []any
	ChildNodes      *DOMNodeList
	ParentNode      any
	PreviousSibling any
	NextSibling     any
	OwnerDocument   *DOMDocument
	TagName         string
	TextContent     string
	FirstChild      any
	LastChild       any
	Attrs           map[string]string
	// attrOrder is the order the document spelled the attribute names in.
	attrOrder []string
	// piSelfClose marks a processing instruction the HTML parse read, whose
	// data keeps the `?` the source spelled; the serialisation then writes a
	// bare `>`. A `createProcessingInstruction` node writes `?>` as php does.
	piSelfClose bool
	// emptyElement marks an XML start tag written self-closing, which
	// XMLReader reports with no separate end element.
	emptyElement bool
	// Attributes is the map php exposes on a node: its length and the
	// DOMAttr at each position.
	Attributes *DOMNodeList
	parent     *domNode
	self       any
}

func newDOMDocument() *DOMDocument {
	return &DOMDocument{ChildNodes: &DOMNodeList{}}
}

func newDOMElement(name, value string) *DOMElement {
	e := &DOMElement{}
	e.NodeName = strings.ToLower(name)
	e.LocalName = e.NodeName
	e.TagName = e.NodeName
	e.NodeType = 1
	e.NodeValue = value
	e.TextContent = value
	e.Attrs = map[string]string{}
	e.ChildNodes = &DOMNodeList{}
	e.self = e
	if value != "" {
		// php's createElement($name, $value) and DOMElement::__construct add
		// the value as a text child, not only as nodeValue.
		t := newDOMText(value)
		t.parent = &e.domNode
		t.OwnerDocument = e.OwnerDocument
		e.children = append(e.children, t)
		e.syncChildList()
	}
	return e
}

// newXMLElement builds an element whose name keeps the case the document
// spelled, which is what the XML parse answers.
func newXMLElement(name string) *DOMElement {
	e := &DOMElement{}
	e.NodeName = name
	e.LocalName = name
	e.TagName = name
	e.NodeType = 1
	e.Attrs = map[string]string{}
	e.ChildNodes = &DOMNodeList{}
	e.self = e
	return e
}

func newDOMText(value string) *DOMText {
	t := &DOMText{}
	t.NodeName = "#text"
	t.NodeType = 3
	t.NodeValue = value
	t.Data = value
	t.TextContent = value
	t.ChildNodes = &DOMNodeList{}
	t.self = t
	return t
}

func newDOMComment(value string) *DOMComment {
	c := &DOMComment{}
	c.NodeName = "#comment"
	c.NodeType = 8
	c.NodeValue = value
	c.Data = value
	c.TextContent = value
	c.ChildNodes = &DOMNodeList{}
	c.self = c
	return c
}

func newDOMProcessingInstruction(content string) *DOMProcessingInstruction {
	p := &DOMProcessingInstruction{}
	p.NodeName, p.NodeValue = content, ""
	if cut := strings.IndexAny(content, " \t\r\n\f"); cut >= 0 {
		p.NodeName = content[:cut]
		p.NodeValue = strings.TrimLeft(content[cut:], " \t\r\n\f")
	}
	p.Target = p.NodeName
	p.Data = p.NodeValue
	p.NodeType = 7
	p.TextContent = p.NodeValue
	p.piSelfClose = true
	p.ChildNodes = &DOMNodeList{}
	p.self = p
	return p
}

func newDOMCdataSection(value string) *DOMCdataSection {
	c := &DOMCdataSection{}
	c.NodeName = "#cdata-section"
	c.NodeType = 4
	c.NodeValue = value
	c.Data = value
	c.TextContent = value
	c.ChildNodes = &DOMNodeList{}
	c.self = c
	return c
}

// LoadHTML parses html into the document, replacing the tree it held, in the
// shape php's HTML parse answers: a doctype unless LIBXML_HTML_NODEFDTD is
// passed, any leading comment or processing instruction, and one html element
// whose head and body hold the content. Empty input answers true where php
// 8.4 raises ValueError, which no caller here passes.
func (d *DOMDocument) LoadHTML(html string, flags ...int64) bool {
	d.root = parseHTMLDocument(html, d, domFlagBits(flags))
	d.htmlDoc = true
	d.DocumentElement = nil
	d.syncChildren()
	for _, child := range d.root.children {
		if n := nodeOf(child); n != nil && n.NodeType == 1 && n.NodeName == "html" {
			if e, ok := n.self.(*DOMElement); ok {
				d.DocumentElement = e
			}
			break
		}
	}
	return true
}

// SaveXML serialises the named node, or the whole document without one.
func (d *DOMDocument) SaveXML(node ...any) string {
	if len(node) > 0 && node[0] != nil {
		if n := nodeOf(node[0]); n != nil {
			return saveDOMNode(n)
		}
	}
	if d.root == nil {
		return ""
	}
	var b strings.Builder
	for _, child := range d.root.children {
		b.WriteString(saveDOMNode(nodeOf(child)))
	}
	return b.String()
}

// SaveHTML serialises one node, or an HTML document as php does: the doctype
// line, the prolog nodes and the html element, closed by a newline.
func (d *DOMDocument) SaveHTML(node ...any) string {
	if len(node) > 0 && node[0] != nil {
		return saveHTMLNode(nodeOf(node[0]))
	}
	if !d.htmlDoc {
		return d.SaveXML()
	}
	var b strings.Builder
	if d.docType != "" {
		b.WriteString(d.docType)
		b.WriteString("\n")
	}
	for _, child := range d.root.children {
		// The doctype line is written above; the node the factory attached
		// carries the same name and is skipped here.
		if n := nodeOf(child); n != nil && n.NodeType == 10 {
			continue
		}
		b.WriteString(saveHTMLNode(nodeOf(child)))
	}
	b.WriteString("\n")
	return b.String()
}

// AppendChild attaches a node below the document and answers it, which is how
// a tree is built by hand: `$doc->appendChild($doc->createElement('root'))`.
// The first element becomes documentElement.
func (d *DOMDocument) AppendChild(child any) any {
	if nodeOf(child) == nil {
		return nil
	}
	if d.root == nil {
		d.root = &domNode{NodeName: "#document", NodeType: 9}
		d.root.self = d
	}
	c := nodeOf(child)
	c.OwnerDocument = d
	c.parent = d.root
	d.root.children = append(d.root.children, child)
	d.root.reflow()
	d.syncChildren()
	if e, ok := child.(*DOMElement); ok && d.DocumentElement == nil {
		d.DocumentElement = e
	}
	return child
}

// syncChildren mirrors the document's tree into the childNodes property a
// serialiser walks. root and ChildNodes share the slice the appends built.
func (d *DOMDocument) syncChildren() {
	if d.root == nil {
		d.ChildNodes = &DOMNodeList{}
		return
	}
	d.root.syncChildList()
	d.ChildNodes = d.root.ChildNodes
	d.TextContent = domTextContent(d.root)
}

// RemoveChild detaches a node from the document and answers it. php's
// DOMDocument extends DOMNode, so a caller drops the document element before
// it serialises the doctype alone.
func (d *DOMDocument) RemoveChild(child any) any {
	if d.root == nil {
		return nil
	}
	out := d.root.RemoveChild(child)
	d.syncChildren()
	if e, ok := child.(*DOMElement); ok && d.DocumentElement == e && out != nil {
		d.DocumentElement = nil
	}
	return out
}

// CreateElement builds an element node owned by the document.
func (d *DOMDocument) CreateElement(name string, value ...string) *DOMElement {
	e := newDOMElement(name, firstString(value))
	e.OwnerDocument = d
	return e
}

// CreateElementNS builds an element under a namespace; the name is the
// qualified one and the namespace is what the serializer checks for a local
// element.
func (d *DOMDocument) CreateElementNS(namespace any, name string) *DOMElement {
	e := newDOMElement(name, "")
	e.NamespaceURI = namespace
	e.OwnerDocument = d
	return e
}

// CreateDocumentFragment builds a container the parser fills before it
// inserts the nodes into a document.
func (d *DOMDocument) CreateDocumentFragment() *DOMDocumentFragment {
	f := &DOMDocumentFragment{}
	f.NodeName = "#document-fragment"
	f.NodeType = 11
	f.OwnerDocument = d
	f.ChildNodes = &DOMNodeList{}
	f.self = f
	return f
}

// CreateCDATASection builds a CDATA node owned by the document.
func (d *DOMDocument) CreateCDATASection(value string) *DOMCdataSection {
	c := newDOMCdataSection(value)
	c.OwnerDocument = d
	return c
}

// CreateProcessingInstruction builds a `<?target data?>` node owned by the
// document.
func (d *DOMDocument) CreateProcessingInstruction(target, data string) *DOMProcessingInstruction {
	p := newDOMProcessingInstruction(target)
	p.NodeValue = data
	p.Data = data
	p.TextContent = data
	p.piSelfClose = false
	p.OwnerDocument = d
	return p
}

// ImportNode copies a node into the document; the HTML5 parser asks for it
// when it inserts content it parsed into a second document.
func (d *DOMDocument) ImportNode(node any, _ ...bool) any {
	n := nodeOf(node)
	if n == nil {
		return nil
	}
	n.OwnerDocument = d
	return n.self
}

// CreateTextNode builds a text node owned by the document.
func (d *DOMDocument) CreateTextNode(value string) *DOMText {
	t := newDOMText(value)
	t.OwnerDocument = d
	return t
}

// CreateComment builds a comment node owned by the document.
func (d *DOMDocument) CreateComment(value string) *DOMComment {
	c := newDOMComment(value)
	c.OwnerDocument = d
	return c
}

// GetElementsByTagName answers every element of that name below the document.
func (d *DOMDocument) GetElementsByTagName(name string) *DOMNodeList {
	out := &DOMNodeList{}
	if d.root == nil {
		return out
	}
	want := strings.ToLower(name)
	var walk func(*domNode)
	walk = func(n *domNode) {
		if n.NodeType == 1 && (want == "*" || n.NodeName == want || strings.ToLower(n.NodeName) == want) {
			out.items = append(out.items, n.self)
		}
		for _, child := range n.children {
			if c := nodeOf(child); c != nil {
				walk(c)
			}
		}
	}
	for _, child := range d.root.children {
		if c := nodeOf(child); c != nil {
			walk(c)
		}
	}
	out.Length = int64(len(out.items))
	return out
}

// GetElementById is the lookup a page uses when it names an id.
func (d *DOMDocument) GetElementById(id string) any {
	list := d.GetElementsByTagName("*")
	for _, item := range list.items {
		if n := nodeOf(item); n != nil && n.Attrs["id"] == id {
			return item
		}
	}
	return nil
}

// GetElementsByTagName answers every element of that name below the node.
func (n *domNode) GetElementsByTagName(name string) *DOMNodeList {
	out := &DOMNodeList{}
	want := strings.ToLower(name)
	var walk func(*domNode)
	walk = func(n *domNode) {
		if n.NodeType == 1 && (want == "*" || n.NodeName == want || strings.ToLower(n.NodeName) == want) {
			out.items = append(out.items, n.self)
		}
		for _, child := range n.children {
			if c := nodeOf(child); c != nil {
				walk(c)
			}
		}
	}
	for _, child := range n.children {
		if c := nodeOf(child); c != nil {
			walk(c)
		}
	}
	out.Length = int64(len(out.items))
	return out
}

// GetAttribute answers the attribute value, or "" when the node has none.
func (n *domNode) GetAttribute(name string) string {
	if n.Attrs == nil {
		return ""
	}
	if value, ok := n.Attrs[name]; ok {
		return value
	}
	return n.Attrs[strings.ToLower(name)]
}

// GetAttributeNS answers the attribute with that local name, whatever prefix
// the document gave it, as php reads `xsi:noNamespaceSchemaLocation`.
func (n *domNode) GetAttributeNS(_, name string) string {
	if n.Attrs == nil {
		return ""
	}
	name = strings.TrimPrefix(name, "xsi:")
	if value, ok := n.Attrs[name]; ok {
		return value
	}
	for key, value := range n.Attrs {
		if local := key[strings.LastIndexByte(key, ':')+1:]; local == name {
			return value
		}
	}
	return ""
}

// SetAttribute writes an attribute and keeps the attribute list current.
func (n *domNode) SetAttribute(name, value string) any {
	n.setAttr(name, value)
	n.syncAttributes()
	return nil
}

// RemoveAttribute drops the attribute and keeps the attribute list current.
func (n *domNode) RemoveAttribute(name string) {
	if n.Attrs == nil {
		return
	}
	delete(n.Attrs, name)
	delete(n.Attrs, strings.ToLower(name))
	n.syncAttributes()
}

// SetAttributeNS writes a namespaced attribute. This binding matches
// attributes by name, so the namespace is accepted and dropped.
func (n *domNode) SetAttributeNS(_, name, value string) any {
	n.setAttr(name, value)
	return nil
}

// SetIDAttribute marks an attribute as the element's id. Nothing here reads
// the mark, so the call is accepted and answers nothing.
func (n *domNode) SetIDAttribute(_ string, _ bool) {}

// HasAttributes reports whether the element carries an attribute.
func (n *domNode) HasAttributes() bool { return n != nil && len(n.Attrs) > 0 }

// HasChildNodes reports whether the node holds a child, as php's node does.
func (n *domNode) HasChildNodes() bool { return n != nil && len(n.children) > 0 }

// HasChildNodes reports whether the document holds a child node.
func (d *DOMDocument) HasChildNodes() bool {
	return d != nil && d.root != nil && len(d.root.children) > 0
}

// XInclude answers 0, the substitution count of a document that includes
// nothing; the parse never reads an include.
func (d *DOMDocument) XInclude() int64 { return 0 }

// HasAttribute reports whether the node carries the attribute.
func (n *domNode) HasAttribute(name string) bool {
	if n.Attrs == nil {
		return false
	}
	if _, ok := n.Attrs[name]; ok {
		return true
	}
	_, ok := n.Attrs[strings.ToLower(name)]
	return ok
}

// AppendChild attaches child and answers it.
func (n *domNode) AppendChild(child any) any { return n.appendChild(child) }

// RemoveChild detaches child and answers it.
func (n *domNode) RemoveChild(child any) any {
	c := nodeOf(child)
	if c == nil {
		return nil
	}
	for i, have := range n.children {
		if nodeOf(have) == c {
			n.children = append(n.children[:i], n.children[i+1:]...)
			c.parent = nil
			n.reflow()
			return child
		}
	}
	return nil
}

// appendChild attaches child below n and keeps the sibling links.
func (n *domNode) appendChild(child any) any {
	c := nodeOf(child)
	if c == nil {
		return nil
	}
	c.parent = n
	c.OwnerDocument = n.OwnerDocument
	n.children = append(n.children, child)
	n.reflow()
	return child
}

// reflow recomputes first/last child and the sibling links php exposes.
func (n *domNode) reflow() {
	n.FirstChild, n.LastChild = nil, nil
	for i, child := range n.children {
		c := nodeOf(child)
		if c == nil {
			continue
		}
		c.ParentNode = n.self
		c.PreviousSibling, c.NextSibling = nil, nil
		if i > 0 {
			if prev := nodeOf(n.children[i-1]); prev != nil {
				c.PreviousSibling = prev.self
			}
		}
		if i+1 < len(n.children) {
			if next := nodeOf(n.children[i+1]); next != nil {
				c.NextSibling = next.self
			}
		}
		if i == 0 {
			n.FirstChild = child
		}
		n.LastChild = child
	}
	if n.NodeType == 1 {
		n.NodeValue = domTextContent(n)
		n.TextContent = n.NodeValue
	}
	n.syncChildList()
}

// syncChildList mirrors the tree's children into the live DOMNodeList the
// childNodes property exposes, keeping the pointer a caller may hold.
func (n *domNode) syncChildList() {
	if n.ChildNodes == nil {
		n.ChildNodes = &DOMNodeList{}
	}
	n.ChildNodes.Length = int64(len(n.children))
	n.ChildNodes.items = append(n.ChildNodes.items[:0], n.children...)
}

// nodeOf answers the shared node behind a typed value.
func nodeOf(v any) *domNode {
	switch t := v.(type) {
	case *DOMElement:
		return &t.domNode
	case *DOMText:
		return &t.domNode
	case *DOMComment:
		return &t.domNode
	case *DOMProcessingInstruction:
		return &t.domNode
	case *DOMDocumentFragment:
		return &t.domNode
	case *DOMCdataSection:
		return &t.domNode
	case *DOMDocumentType:
		return &t.domNode
	}
	return nil
}

func firstString(values []string) string {
	if len(values) > 0 {
		return values[0]
	}
	return ""
}
