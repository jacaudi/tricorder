package fixture

// LoadError holds its cause but has no Unwrap; errunwrap wants one.
type LoadError struct {
	Path string
	Err  error
}

func (e *LoadError) Error() string { return e.Path + ": " + e.Err.Error() }
