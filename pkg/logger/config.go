package logger

var _Config *Config

func DefaultConfig() *Config {
	return &Config{
		Level:    "warn",
		Format:   "json",
		Output:   "stdout",
		FilePath: "",
	}
}

func SetConfig(c *Config) {
	_Config = c
}

func GetConfig() *Config {
	if _Config == nil {
		return DefaultConfig()
	}
	return _Config
}

type Config struct {
	Level    string
	Format   string
	Output   string
	FilePath string
}
