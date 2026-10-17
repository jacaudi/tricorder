package a

type Worker struct{}

func New() *Worker { return nil } // want `^New is a library constructor$`

func NewWorker() *Worker { return nil } // want `^NewWorker is a library constructor$`

func New2() *Worker { return nil } // want `^New2 is a library constructor$`

func New_x() *Worker { return nil } // want `^New_x is a library constructor$`

func newWorker() *Worker { return nil } // want `^newWorker is a library constructor$`

func Newsletter() {}

func newsletter() {}

func renew() {}

// A function named new, shadowing the builtin, is not New.
func new() {}

type Builder struct{}

func (b *Builder) Build() *Worker { return nil } // want `^Build is a library constructor$`

func (Builder) NewWorker() {}

func (b *Builder) build() {}

func Build() {}
