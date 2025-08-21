package modules

import (
	"flag"

	"github.com/spf13/viper"
)

type Config struct {
	configPath string
	configType string
}

func NewConfig() *Config {
	cfg := &Config{}
	flag.StringVar(&cfg.configPath, "config", "config.yaml", "config file path")
	flag.StringVar(&cfg.configType, "config-type", "yaml", "config file type")
	return cfg
}

func (cfg *Config) Init() error {
	flag.Parse()
	viper.SetConfigFile(cfg.configPath)
	viper.SetConfigType(cfg.configType)
	return viper.ReadInConfig()
}

func (cfg *Config) Sort() int {
	return -9999
}
