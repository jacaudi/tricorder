package singleimpl

type Port interface{ Do() }

type Adapter struct{}

func (Adapter) Do() {}
