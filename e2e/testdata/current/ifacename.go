package fixture

// Resolution finds a name's address.
type Resolution interface { // one-method interface not named with -er
	Resolve(name string) string
}
