//go:build phpx

package phpx

import "github.com/titpetric/phpx/runner"

// dom_html5.go is PHP 8.4's Dom\HTMLDocument entry points that Symfony's
// HtmlSanitizer NativeParser calls. The document and its nodes are the same
// DOMDocument/DOMElement values DOMDocument::loadHTML builds; the parser's
// return type and the sanitizer's visitor walk read the properties those
// types already answer.

// registerDomHTML5 installs the Dom\HTMLDocument static constructors.
func registerDomHTML5(rt *runner.Runtime) {
	rt.RegisterFunc("Dom\\HTMLDocument::createFromString", func(source string, rest ...any) *DOMDocument {
		doc := newDOMDocument()
		if !doc.LoadHTML(source) {
			return nil
		}
		return doc
	})
	rt.RegisterFunc("Dom\\HTMLDocument::createEmpty", func(rest ...any) *DOMDocument {
		return newDOMDocument()
	})
	rt.RegisterFunc("Dom\\HTMLDocument::createFromFile", func(filename string, rest ...any) *DOMDocument {
		doc := newDOMDocument()
		if !doc.LoadHTMLFile(filename) {
			return nil
		}
		return doc
	})
	rt.RegisterConstructor("Dom\\HTMLDocument", func(rest ...any) *DOMDocument { return newDOMDocument() })
	rt.RegisterConstructor("Dom\\XMLDocument", func(rest ...any) *DOMDocument { return newDOMDocument() })
	rt.RegisterFunc("Dom\\XMLDocument::createFromString", func(source string, rest ...any) *DOMDocument {
		doc := newDOMDocument()
		if !doc.LoadXML(source) {
			return nil
		}
		return doc
	})
	rt.RegisterFunc("Dom\\XMLDocument::createFromFile", func(filename string, rest ...any) *DOMDocument {
		doc := newDOMDocument()
		if !doc.Load(filename) {
			return nil
		}
		return doc
	})
}
