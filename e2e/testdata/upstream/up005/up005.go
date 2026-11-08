// Package up005 shows initialisms with mixed case.
package up005

// ServeUrl returns a constant.
func ServeUrl() int { return 1 } // UP-5: URL

// UserId returns a constant.
func UserId() int { return 2 } // UP-5: ID

// HttpPort returns a constant.
func HttpPort() int { return 3 } // UP-5: HTTP

// OpenDb returns a constant.
func OpenDb() int { return 4 } // UP-5: DB

// BlockDdos returns a constant.
func BlockDdos() int { return 5 } // UP-5: DDoS

// IosVersion returns a constant.
func IosVersion() int { return 6 } // UP-5: iOS

// GrpcPort returns a constant.
func GrpcPort() int { return 7 } // UP-5: gRPC

// Ports returns the default ports.
func Ports() int {
	grpcServer := 1 // UP-5: unexported gRPC (want gRPCServer)
	iosVersion := 2 // UP-5: unexported iOS (want iOSVersion)
	return grpcServer + iosVersion
}
