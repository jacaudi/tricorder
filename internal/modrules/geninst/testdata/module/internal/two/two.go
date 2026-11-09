// Package two instantiates generics of package one.
package two

import "fixture/geninst/internal/one"

// Item is a type argument of another package.
type Item struct{}

func Use() {
	_ = one.Shared(3)
	one.Qual[*Item]()
}
