// Package fakeonly has an interface whose only implementation is a fake.
package fakeonly

// Port has one implementation, a test fake.
type Port interface{ DoFakeonly() }
