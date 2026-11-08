package iface

// Status is an exported interface another package implements.
type Status interface {
	GetStatus() int     // want `^GetStatus has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`
	GetParam(n int) int // want `^GetParam has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`
}

// Getter is a generic exported interface.
type Getter[T any] interface {
	GetValue() T // // want `^GetValue has a Get prefix; name it after what it returns \(Effective Go: getters; Google style: getters\)$`
}
