// Package consumeruser takes the interface of consumed as a parameter.
package consumeruser

import "fixture/ifaceowner/consumed"

// Use takes the interface.
func Use(s consumed.Store) { s.GetConsumed() }
