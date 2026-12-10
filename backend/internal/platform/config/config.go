package config

import (
	"fms/internal/platform/config/options"
	"fmt"
	"strings"
)

type Config struct {
	Auth     options.AuthSettings     `mapstructure:"auth"`
	Server   options.ServerSettings   `mapstructure:"server"`
	Database options.DatabaseSettings `mapstructure:"database"`
	Log      options.LogSettings      `mapstructure:"log"`
}

func (c *Config) Validate() error {
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("server.port must be between 1 and 65535")
	}
	if strings.TrimSpace(c.Database.DSN) == "" {
		return fmt.Errorf("database.dsn is required")
	}
	if c.Log.Level == "" {
		c.Log.Level = "info"
	}
	switch c.Log.Level {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("log.level invalid: %q", c.Log.Level)
	}
	return nil
}
