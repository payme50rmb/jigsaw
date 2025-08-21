package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type ZapLogger struct {
	zapLogger *zap.SugaredLogger
}

func asZapLevel(level string) zapcore.Level {
	switch level {
	case "debug":
		return zap.DebugLevel
	case "info":
		return zap.InfoLevel
	case "warn":
		return zap.WarnLevel
	case "error":
		return zap.ErrorLevel
	}
	return zap.InfoLevel
}

func asZapEncoding(format string) string {
	switch format {
	case "json":
		return "json"
	case "console":
		return "console"
	case "text":
		return "console"
	}
	return "json"
}

func NewZapLogger() (Logger, error) {
	cfg := GetConfig()
	var outputPaths []string
	if cfg.Output != "file" {
		outputPaths = []string{cfg.Output}
	} else {
		outputPaths = []string{cfg.FilePath}
	}
	config := zap.Config{
		Level:       zap.NewAtomicLevelAt(asZapLevel(cfg.Level)),
		Development: false,
		Sampling: &zap.SamplingConfig{
			Initial:    100,
			Thereafter: 100,
		},
		Encoding: asZapEncoding(cfg.Format),
		EncoderConfig: zapcore.EncoderConfig{
			TimeKey:        "ts",
			LevelKey:       "level",
			NameKey:        "logger",
			CallerKey:      "caller",
			FunctionKey:    zapcore.OmitKey,
			MessageKey:     "msg",
			StacktraceKey:  "stacktrace",
			LineEnding:     zapcore.DefaultLineEnding,
			EncodeLevel:    zapcore.CapitalLevelEncoder,
			EncodeTime:     zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05"),
			EncodeDuration: zapcore.SecondsDurationEncoder,
			EncodeCaller:   zapcore.ShortCallerEncoder,
		},
		OutputPaths:       outputPaths,
		ErrorOutputPaths:  outputPaths,
		DisableCaller:     true,
		DisableStacktrace: true,
	}
	zaplogger, err := config.Build()
	if err != nil {
		return nil, err
	}
	return &ZapLogger{zapLogger: zaplogger.Sugar()}, nil
}

func (l *ZapLogger) Debug(msg string) {
	l.zapLogger.Debug(msg)
}

func (l *ZapLogger) Info(msg string) {
	l.zapLogger.Info(msg)
}

func (l *ZapLogger) Warn(msg string) {
	l.zapLogger.Warn(msg)
}

func (l *ZapLogger) Error(msg string, err error) {
	l.zapLogger.With("error", err).Error(msg)
}

func (l *ZapLogger) Log(level string, msg string) {
	l.zapLogger.Log(asZapLevel(level), msg)
}

func (l *ZapLogger) F(key string, value any) Logger {
	return &ZapLogger{zapLogger: l.zapLogger.With(key, value)}
}

func (l *ZapLogger) W(kvs ...any) Logger {
	return &ZapLogger{zapLogger: l.zapLogger.With(kvs...)}
}
