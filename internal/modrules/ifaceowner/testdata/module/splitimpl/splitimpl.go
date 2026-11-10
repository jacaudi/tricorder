// Package splitimpl implements split.Store twice.
package splitimpl

type A struct{}

func (A) GetSplit() {}

type B struct{}

func (B) GetSplit() {}
