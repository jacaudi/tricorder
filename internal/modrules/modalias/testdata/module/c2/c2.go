// Package c2 imports the libraries under the names the tests expect.
package c2

import (
	. "fixture/modalias/lib/blank"
	dfltlib "fixture/modalias/lib/dflt"
	d1 "fixture/modalias/lib/dup"
	m2 "fixture/modalias/lib/many"
	my "fixture/modalias/lib/mixed"
	sm "fixture/modalias/lib/same"
	ra "fixture/modalias/lib/tri"
	tb "fixture/modalias/lib/two"
	w3 "fixture/modalias/lib/within"
)

// mixed makes the my alias of lib/mixed a collision rename.
var mixed = my.Name

// Names returns every library's name.
func Names() []string {
	return []string{Name, dfltlib.Name, d1.Name, m2.Name, mixed, sm.Name, ra.Name, tb.Name, w3.Name}
}
