// Package transimpl imports trans through transmid.
package transimpl

import "fixture/single/transmid"

// Adapter implements trans.Port.
type Adapter struct{ Item transmid.Item }

// DoTrans implements trans.Port.
func (Adapter) DoTrans() {}
