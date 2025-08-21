package logger

type Logger interface {
	Debug(msg string)
	Info(msg string)
	Warn(msg string)
	Error(msg string, err error)
	Log(level string, msg string)
	F(key string, value any) Logger
	W(kvs ...any) Logger
}
