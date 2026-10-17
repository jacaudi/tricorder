package fixture

// IsNotFound reports whether err is a not-found error; errstrcmp wants errors.Is.
func IsNotFound(err error) bool {
	return err.Error() == "not found"
}
