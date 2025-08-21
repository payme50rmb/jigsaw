package logger

import (
	"fmt"
)

var _Default Logger

func Default() Logger {
	if _Default == nil {
		_Default = New()
	}
	return _Default
}

// New create a logger with kvs
// kvs must be even
func New(kvs ...any) Logger {
	l, err := NewZapLogger()
	if err != nil {
		panic(err)
	}
	return l.W(kvs...)
}

func Info(msg string, kvs ...any) {
	Default().W(kvs...).Info(msg)
}

func Error(msg string, err error, kvs ...any) {
	Default().W(kvs...).Error(msg, err)
}

func Debug(msg string, kvs ...any) {
	Default().W(kvs...).Debug(msg)
}

func Warn(msg string, kvs ...any) {
	Default().W(kvs...).Warn(msg)
}

func Errorf(format string, a ...any) {
	Default().Error(fmt.Sprintf(format, a...), nil)
}

func Infof(format string, a ...any) {
	Default().Info(fmt.Sprintf(format, a...))
}

func Debugf(format string, a ...any) {
	Default().Debug(fmt.Sprintf(format, a...))
}

func Warnf(format string, a ...any) {
	Default().Warn(fmt.Sprintf(format, a...))
}
