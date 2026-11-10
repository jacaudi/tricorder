package singleimpl

type Port interface{ Do() }

type Adapter struct{}

func (Adapter) Do() {}

// Use takes the interface, so the package consumes it (ifaceowner) and exports it (localiface).
func Use(p Port) { p.Do() }
