package iface

// Status is an exported interface another package implements.
type Status interface {
	GetDdosStatus() int     // want `^GetDdosStatus spells Ddos; write GetDDoSStatus \(Google style: initialisms\)$`
	GetDdosParam(n int) int // want `^GetDdosParam spells Ddos; write GetDDoSParam \(Google style: initialisms\)$`
}
