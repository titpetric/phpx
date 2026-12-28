//go:build phpx

package runner

import (
	"fmt"
	"strings"

	"github.com/titpetric/phpx/model"
)

// PhpxClassOfError names a host error with no class of its own as php's Error.
func PhpxClassOfError(value any) (string, bool) {
	if _, ok := value.(error); ok {
		return "Error", true
	}
	return "", false
}

// PhpxClassOf names the class a script sees for a value, or "" when it names
// none. get_debug_type() reads it for an object a binding built.
func PhpxClassOf(value any) string { return instanceOfClass(value) }

// phpxHostParents names the parent php gives the built-in host classes a Go
// binding builds. DOMNode is the root of the DOM tree: an element, document,
// text node or CDATA section is an instance of it, and the character data
// nodes are DOMCharacterData.
var phpxHostParents = map[string]string{
	"DOMElement":               "DOMNode",
	"DOMAttr":                  "DOMNode",
	"DOMDocument":              "DOMNode",
	"DOMDocumentFragment":      "DOMNode",
	"DOMDocumentType":          "DOMNode",
	"DOMProcessingInstruction": "DOMNode",
	"DOMCharacterData":         "DOMNode",
	"DOMText":                  "DOMCharacterData",
	"DOMComment":               "DOMCharacterData",
	"DOMCdataSection":          "DOMCharacterData",
}

// phpxHostDescends reports whether the host class named have is want or derives from it.
func phpxHostDescends(have, want string) bool {
	want = strings.TrimPrefix(want, "\\")
	for c := have; c != ""; c = phpxHostParents[c] {
		if strings.EqualFold(c, want) {
			return true
		}
	}
	return false
}

// phpxHostThrowableIs answers `$e instanceof Name` for a throwable a Go binding built.
func phpxHostThrowableIs(value any, want string) bool {
	if have := goTypeName(value); have != "" {
		if _, host := phpxHostParents[have]; host && phpxHostDescends(have, want) {
			return true
		}
	}
	if obj, ok := value.(*model.Object); ok && obj.Class != nil && strings.EqualFold(want, "Traversable") {
		// Iterator and IteratorAggregate both extend Traversable.
		for _, name := range obj.Class.Implements {
			if strings.EqualFold(name, "iterator") || strings.EqualFold(name, "iteratoraggregate") ||
				strings.EqualFold(name, "recursiveiterator") || strings.EqualFold(name, "outeriterator") {
				return true
			}
		}
		return false
	}
	if _, ok := value.(PhpxHostIterator); ok {
		switch strings.ToLower(want) {
		case "traversable", "iterator", "generator":
			return true
		}
	}
	if name := fmt.Sprintf("%T", value); strings.HasPrefix(name, "*phpx.DateTime") && strings.EqualFold(want, "DateTimeInterface") {
		return strings.HasSuffix(name, "DateTime") || strings.HasSuffix(name, "DateTimeImmutable")
	}
	err, ok := value.(error)
	if !ok {
		return false
	}
	// A go error no class names is still catchable, and matchCatchType takes
	// it for Throwable, so instanceof must agree with the catch.
	if strings.EqualFold(want, "Throwable") {
		return true
	}
	class, ok := throwableClassOf(err)
	if !ok {
		return false
	}
	for class != "" {
		if strings.EqualFold(want, class) {
			return true
		}
		next := ""
		for _, pair := range phpxThrowableParents {
			if strings.EqualFold(pair[0], class) {
				next = pair[1]
				break
			}
		}
		class = next
	}
	return false
}
