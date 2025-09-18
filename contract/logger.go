package contract

type Logger interface {
	Print(msg string, kvs ...any)
	Error(msg string, err error, kvs ...any)
}
