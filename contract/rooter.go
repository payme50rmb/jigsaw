package contract

type Rooter interface {
	Module
	Applier
	Runner
	Initer
	Closer
}
