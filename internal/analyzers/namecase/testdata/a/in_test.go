package a

import "testing"

// Test files are checked too (D173).
func TestNames(t *testing.T) {
	grpcInTest := 1   // want `^grpcInTest spells grpc; write gRPCInTest`
	const kInTest = 2 // want `^constant kInTest has a k prefix`
	_, _ = grpcInTest, kInTest
}
