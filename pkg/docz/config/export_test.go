package config

// ValidateErr is Validate as it was through v2, for the tests written
// against that shape: the warnings' wording and the first error, which
// still wraps its block's sentinel.
func ValidateErr(c *Config) ([]string, error) {
	var (
		warnings []string
		first    error
	)

	for _, is := range c.issues() {
		switch {
		case is.err == nil:
			warnings = append(warnings, is.found.Detail)
		case first == nil:
			first = is.err
		}
	}

	return warnings, first
}
