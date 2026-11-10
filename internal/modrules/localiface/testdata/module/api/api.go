// Package api names its interface in the exported API: modcheck.InExportedAPI
// walks every way to do that (its tests), so one is enough here.
package api

// FuncParam is a parameter of an exported function.
type FuncParam interface{ A() }

// TakesParam takes the interface.
func TakesParam(FuncParam) {}
