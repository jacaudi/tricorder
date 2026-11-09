// Package shareduser uses another package's interface.
package shareduser

import "fixture/localiface/shared"

func use(w shared.Walker) { w.Walk("") }
