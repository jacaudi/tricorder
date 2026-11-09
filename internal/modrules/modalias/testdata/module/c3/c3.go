// Package c3 imports the libraries under the names the tests expect.
package c3

import (
	bl "fixture/modalias/lib/blank"
	df "fixture/modalias/lib/dflt"
	d2 "fixture/modalias/lib/dup"
	m3 "fixture/modalias/lib/many"
	mz "fixture/modalias/lib/mixed"
	sm "fixture/modalias/lib/same"
	t3 "fixture/modalias/lib/tf"
	rb "fixture/modalias/lib/tri"
)

// mixed makes the mz alias of lib/mixed a collision rename.
var mixed = mz.Name

// Names returns every library's name.
func Names() []string {
	return []string{bl.Name, df.Name, d2.Name, m3.Name, mixed, sm.Name, t3.Name, rb.Name}
}
