package runner

// GetPropertyQuiet reads one property of an isset() or empty() argument. The
// interpreter brackets the same read with phpxQuietEnter, and the bytecode
// engine marks it at compile time; both make php ask __isset before __get and
// read no magic body under the flag. A final read is the property whose
// existence the call answers, which isset() takes from __isset alone.
func (h flatHost) GetPropertyQuiet(receiver any, name string, final bool) any {
	h.runtime.phpxQuietEnter(final)
	defer h.runtime.phpxQuietLeave()
	return h.runtime.helperGet(&scopeRef{})(receiver, name)
}
