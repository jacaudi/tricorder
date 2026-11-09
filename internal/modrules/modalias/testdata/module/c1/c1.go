// Package c1 imports the libraries under the names the tests expect.
package c1

import (
	_ "fixture/modalias/lib/blank"
	"fixture/modalias/lib/dflt"
	d1 "fixture/modalias/lib/dup"
	g1 "fixture/modalias/lib/gen"
	m1 "fixture/modalias/lib/many"
	mx "fixture/modalias/lib/mixed"
	sm "fixture/modalias/lib/same"
	rc "fixture/modalias/lib/tri"
	ta "fixture/modalias/lib/two"
	w1 "fixture/modalias/lib/within"
)

// Names returns every library's name.
func Names() []string {
	return []string{dfltlib.Name, d1.Name, g1.Name, m1.Name, mx.Name, sm.Name, rc.Name, ta.Name, w1.Name}
}
