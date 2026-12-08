package phpval

// PhpxObjectHost, set by the runner, answers the Go value behind a script
// object that extends a host class, such as a Carbon date.
var PhpxObjectHost func(v any) (any, bool)
