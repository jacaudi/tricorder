package fixture

type notFound struct{}

func (*notFound) Error() string { return "not found" }

func find(key string) *notFound {
	if key == "" {
		return &notFound{}
	}
	return nil
}

// Lookup returns find's result as an error; typednilerr wants a literal nil.
func Lookup(key string) error {
	return find(key)
}
