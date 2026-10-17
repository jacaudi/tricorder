package fixture

// refrecvSet is a set; refrecv wants a value receiver on Has.
type refrecvSet map[string]bool

func (s *refrecvSet) Has(k string) bool { return (*s)[k] }
