package helpers

import "github.com/payme50rmb/jigsaw/contract"

var _ contract.Logger = (*FuncLogger)(nil)

var NoopLogger = FuncLogger(func(msg string, kvs ...any) {})

type FuncLogger func(msg string, kvs ...any)

func (f FuncLogger) Print(msg string, kvs ...any) {
	f(msg, kvs...)
}

func (f FuncLogger) Error(msg string, err error, kvs ...any) {
	f(msg, append([]any{"error", err}, kvs...)...)
}
