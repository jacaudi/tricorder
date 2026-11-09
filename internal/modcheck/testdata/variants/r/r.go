// Package r imports p and names one of its types in an interface.
package r

import "fixture/variants/p"

// Taker takes an item of p.
type Taker interface {
	Take(p.Item)
}
