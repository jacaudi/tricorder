package foreign

import "a/foreign/iface"

type impl struct{}

// GetDdosStatus satisfies iface.Status, so its name is not impl's to choose.
func (impl) GetDdosStatus() int { return 1 }

// Parameters of a foreign method are still the author's names.
func (impl) GetDdosParam(grpcParam int) int { return grpcParam } // want `^grpcParam spells grpc; write gRPCParam \(Google style: initialisms\)$`

var _ iface.Status = impl{}

type other struct{}

// A same-named method with another signature is not fixed by the interface.
func (other) GetDdosStatus(n int) int { return n } // want `^GetDdosStatus spells Ddos; write GetDDoSStatus \(Google style: initialisms\)$`

type third struct{}

// A method no imported interface declares is reported.
func (third) GetDdosState() int { return 1 } // want `^GetDdosState spells Ddos; write GetDDoSState \(Google style: initialisms\)$`

// A function, not a method, is never fixed by an interface.
func GetDdosStatus() int { return 1 } // want `^GetDdosStatus spells Ddos; write GetDDoSStatus \(Google style: initialisms\)$`
