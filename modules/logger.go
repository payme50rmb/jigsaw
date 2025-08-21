package modules

import (
	"github.com/payme50rmb/jigsaw/contract"
	"github.com/payme50rmb/jigsaw/pkg/logger"
	"github.com/spf13/viper"
)

type Logger struct {
}

func NewLogger() *Logger {
	return &Logger{}
}

func (l *Logger) Name() contract.ModuleName {
	return "pkg.modules.logger"
}

func (l *Logger) Init() error {
	var cfg logger.Config
	if err := viper.UnmarshalKey("logger", &cfg); err != nil {
		return err
	}
	if cfg.Output == "file" {
		if cfg.FilePath == "" {
			cfg.FilePath = "jigsaw.log"
		}
	}
	if cfg.Format == "" {
		cfg.Format = logger.DefaultConfig().Format
	}
	if cfg.Level == "" {
		cfg.Level = logger.DefaultConfig().Level
	}
	logger.SetConfig(&cfg)
	return nil
}
func (l *Logger) Sort() int {
	return -9999
}
