package main

type worker struct{}

func NewWorker() *worker { return nil }

type builder struct{}

func (builder) Build() {}

func main() {}
