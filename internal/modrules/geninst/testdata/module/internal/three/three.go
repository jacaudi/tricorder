// Package three instantiates SameName with two types named alike.
package three

import (
	ia "fixture/geninst/internal/ia/item"
	ib "fixture/geninst/internal/ib/item"
	"fixture/geninst/internal/one"
)

func Use() {
	one.SameName[ia.T]()
	one.SameName[ib.T]()
}
