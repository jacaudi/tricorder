// Package adapter implements deepport.Port without importing it.
package adapter

// Adapter implements deepport.Port.
type Adapter struct{}

// DoDeep implements deepport.Port.
func (Adapter) DoDeep() {}
