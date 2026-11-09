// Package consumer uses an interface declared elsewhere, as Go style asks.
package consumer

import "fixture/localiface/producer"

func use(w producer.Walker) { w.Walk("") }
