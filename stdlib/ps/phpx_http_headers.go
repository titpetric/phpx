//go:build phpx

package ps

import "github.com/titpetric/phpx/runner"

func init() {
	runner.RegisterArea(`Runtime\PX\HTTP\Headers`, registerPhpxHTTPHeaders)
}

// registerPhpxHTTPHeaders installs the pair PHP 8.4 added as the replacements
// for the $http_response_header local. Dompdf's Helpers::getFileContent calls
// both before it reads a file, so akaunting's PDF route stopped on them after
// stream_context_create() was bound. Phpx opens no http stream of its own, so
// there is no last response to name.
func registerPhpxHTTPHeaders(rt *runner.Runtime) {
	rt.RegisterFunc("http_get_last_response_headers", func() any { return nil })
	rt.RegisterFunc("http_clear_last_response_headers", func() any { return nil })
}
