package contract

import "context"

type C interface {
	Runner
	Closer
	Modules() []Module
	Register(module Module)
	Init() error
	Apply() error
}

type Runner interface {
	Run(context.Context) error
}

type Closer interface {
	Close()
}

type Initer interface {
	Init(C) error
}

type Applier interface {
	Apply(C) error
}
