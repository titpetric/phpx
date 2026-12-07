package tests

// phpxFixturesFor drops a `phpx: true` fixture from an untagged, phpscript build.
func phpxFixturesFor(fixtures []*Fixture) []*Fixture {
	if PhpxBuild {
		return fixtures
	}
	out := fixtures[:0]
	for _, fx := range fixtures {
		if fx != nil && fx.Phpx {
			continue
		}
		out = append(out, fx)
	}
	return out
}
