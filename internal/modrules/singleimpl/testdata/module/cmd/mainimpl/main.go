// Command mainimpl implements mainport.Port without importing it.
package main

// Adapter implements mainport.Port.
type Adapter struct{}

// DoMain implements mainport.Port.
func (Adapter) DoMain() {}

func main() {}
