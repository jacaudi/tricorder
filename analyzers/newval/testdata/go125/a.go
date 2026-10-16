package a

func belowGate() *int {
	timeout := 30
	return &timeout
}

func belowGateValue(n int) *int {
	x := n + 1
	return &x
}
