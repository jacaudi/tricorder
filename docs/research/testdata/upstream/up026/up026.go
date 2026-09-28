// Package up026 shows exported top-level names without doc comments.
package up026

import "errors"

func Func() {} // UP-26: undocumented exported func

type Type struct{} // UP-26: undocumented exported type

func (Type) Method() {} // UP-26: undocumented exported method

const Const = 1 // UP-26: undocumented exported const

var ErrVar = errors.New("up026") // UP-26: undocumented exported var
