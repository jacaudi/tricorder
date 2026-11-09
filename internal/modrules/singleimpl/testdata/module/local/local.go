// Package local has an interface with an exported name declared in a function.
package local

// Adapter has the method of the function-local Port.
type Adapter struct{}

// DoLocal has the method of the function-local Port.
func (Adapter) DoLocal() {}

func use() {
	type Port interface{ DoLocal() }
	var _ Port = Adapter{}
}
