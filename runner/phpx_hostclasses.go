//go:build phpx

package runner

import "strings"

// phpxHostPHPClasses names the host constructors that stand for classes php
// itself provides. A host binding such as Mail, Database, Time or
// SharedMemory is a phpscript extension with no php class of that name, and
// a script asking class_exists('mail') must hear php's false: Laravel's
// Router::prependGroupController() checks class_exists($action) to tell an
// invokable controller class from a method name, and a route action `mail`
// would otherwise be taken for a class and fail the app's boot.
var phpxHostPHPClasses = map[string]bool{
	"collator": true, "domcomment": true, "domdocument": true,
	"domelement": true, "domimplementation": true, "domtext": true,
	"domxpath": true, "dateinterval": true, "datetime": true,
	"datetimeimmutable": true, "datetimezone": true, "exception": true,
	"intldateformatter": true, "intlexception": true, "intltimezone": true,
	"locale": true, "normalizer": true, "numberformatter": true,
	"pdo": true, "resourcebundle": true, "sensitiveparametervalue": true,
	"weakreference": true, "xmlreader": true, "xmlwriter": true,
	"ziparchive": true, "finfo": true,
	// PHP 8.4's Dom namespace classes answer to class_exists as php's do.
	`dom\htmldocument`: true, `dom\xpath`: true,
}

// PhpxHiddenConstructorClass reports whether name is a host constructor with
// no php class behind it. class_exists answers false for it unless the script
// declared a class of that name. Runtime\" classes stay visible, as the area
// bindings are addressed through them.
func (rt *Runtime) PhpxHiddenConstructorClass(name string) bool {
	clean := strings.TrimPrefix(name, "\\")
	if strings.HasPrefix(strings.ToLower(clean), `runtime\`) {
		return false
	}
	if _, ok := rt.lookupClass(clean); ok {
		return false
	}
	if phpxInternal(clean) {
		return false
	}
	if _, ok := rt.lookupConstructor(clean); !ok {
		return false
	}
	return !phpxHostPHPClasses[foldName(clean)]
}

// phpxHiddenHostClass reports whether name is a host constructor standing in
// for a php class that an autoloader may still alias, such as Laravel's Mail
// facade: the static call path must let the loader run before deciding.
func (rt *Runtime) phpxHiddenHostClass(name string) bool {
	return rt.PhpxHiddenConstructorClass(name)
}
