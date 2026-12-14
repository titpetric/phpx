package runner

// GetPropertyQuiet reads a property of an isset()/empty() argument, asking __isset first.
func (h flatHost) GetPropertyQuiet(receiver any, name string, final bool) any {
	h.runtime.phpxQuietEnter(final)
	defer h.runtime.phpxQuietLeave()
	return h.runtime.helperGet(&scopeRef{})(receiver, name)
}
