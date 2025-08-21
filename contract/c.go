package contract

import "context"

type C interface {
	Runner
	Closer
	Initer
	Applier
	Modules() []Module
	Register(module Module)
}

type Runner interface {
	Run(context.Context) error
}

type Closer interface {
	Close()
}

type Initer interface {
	Init() error
}

type Applier interface {
	Apply(C) error
}
