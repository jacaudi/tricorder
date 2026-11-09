// Package fakeonly has an interface whose only implementation is a fake.
package fakeonly

// Port has one implementation, a fake in a test file.
type Port interface{ DoFakeonly() }
