package kinds

type grpcType struct { // want `^grpcType spells grpc; write gRPCType`
	grpcField int // want `^grpcField spells grpc; write gRPCField`
	GrpcOK    int
}

type iosAlias = int // want `^iosAlias spells ios; write iOSAlias`

type generic[iosParam any] struct{ v iosParam } // want `^iosParam spells ios; write iOSParam`

type grpcIface interface { // want `^grpcIface spells grpc; write gRPCIface`
	grpcMethod() // want `^grpcMethod spells grpc; write gRPCMethod`
}

func (grpcType) grpcRecvMethod() {} // want `^grpcRecvMethod spells grpc; write gRPCRecvMethod`

func (grpcRecv grpcType) Use() {} // want `^grpcRecv spells grpc; write gRPCRecv`

func params(grpcParam int) (grpcResult int) { // want `^grpcParam spells grpc; write gRPCParam` `^grpcResult spells grpc; write gRPCResult`
	return grpcParam
}

func typeParams[iosT any](v iosT) {} // want `^iosT spells ios; write iOST`

var grpcVar = 1 // want `^grpcVar spells grpc; write gRPCVar`

var grpcA, grpcB = 1, 2 // want `^grpcA spells grpc; write gRPCA` `^grpcB spells grpc; write gRPCB`

func locals(values []int, anything any) {
	grpcLocal := 1                         // want `^grpcLocal spells grpc; write gRPCLocal`
	var iosVar int                         // want `^iosVar spells ios; write iOSVar`
	for iosIdx, iosValue := range values { // want `^iosIdx spells ios; write iOSIdx` `^iosValue spells ios; write iOSValue`
		_, _ = iosIdx, iosValue
	}
	fn := func(grpcLit int) {}             // want `^grpcLit spells grpc; write gRPCLit`
	switch grpcSwitch := anything.(type) { // want `^grpcSwitch spells grpc; write gRPCSwitch`
	case int:
		_ = grpcSwitch
	}
grpcLabel: // want `^grpcLabel spells grpc; write gRPCLabel`
	for {
		break grpcLabel
	}
	_, _, _ = grpcLocal, iosVar, fn
}

// An embedded field takes its name from the type, which is reported where
// it is declared.
type embeds struct {
	grpcType
	grpcIface
	*plain
}

var _ = embeds{}

type plain struct{}
