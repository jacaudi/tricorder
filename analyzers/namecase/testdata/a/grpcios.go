package a

func grpcServer() int { return 1 } // want `^grpcServer spells grpc; write gRPCServer \(Google style: initialisms\)$`

func iosVersion() int { return 2 } // want `^iosVersion spells ios; write iOSVersion \(Google style: initialisms\)$`

func grpc() int { return 3 } // want `^grpc spells grpc; write gRPC \(Google style: initialisms\)$`

func ios() int { return 4 } // want `^ios spells ios; write iOS \(Google style: initialisms\)$`

func grpcA() int { return 5 } // want `^grpcA spells grpc; write gRPCA \(Google style: initialisms\)$`

// Already right, a longer word, or exported (revive var-naming's).
func gRPCServer() int { return 6 }

func iOSVersion() int { return 7 }

func iosevka() int { return 8 }

func grpcx() int { return 9 }

func grpc_server() int { return 10 }

func ios1() int { return 11 }

func GrpcServer() int { return 12 }

func IosVersion() int { return 13 }

func Grpc() int { return 14 }

func gRPC() int { return 15 }

func iOS() int { return 16 }

func igrpc() int { return 17 }

// Both clauses can name one identifier.
func grpcDdos() int { return 18 } // want `^grpcDdos spells Ddos; write grpcDDoS \(Google style: initialisms\)$` `^grpcDdos spells grpc; write gRPCDdos \(Google style: initialisms\)$`

var _ = []func() int{gRPCServer, iOSVersion, iosevka, grpcx, grpc_server, ios1, gRPC, iOS, igrpc}
