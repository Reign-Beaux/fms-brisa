package source

import (
	"fms/internal/platform/config"
	"fmt"
	"github.com/spf13/viper"
	"os"
	"path/filepath"
	"strings"
)

func Load(dir string) (config.Config, error) {
	var c config.Config
	env := os.Getenv("ENV")
	if env == "" {
		env = os.Getenv("APP_ENV")
	}
	if env == "" {
		env = "dev"
	}
	path := filepath.Join(dir, "config."+env+".yaml")
	v := viper.New()
	v.SetConfigFile(path)
	v.SetEnvPrefix("FMS")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	if err := v.ReadInConfig(); err != nil {
		return c, fmt.Errorf("config %s: %w", path, err)
	}
	for _, key := range v.AllKeys() {
		if err := v.BindEnv(key, strings.ToUpper(strings.ReplaceAll(key, ".", "_")), "FMS_"+strings.ToUpper(strings.ReplaceAll(key, ".", "_"))); err != nil {
			return c, fmt.Errorf("config %s: %w", key, err)
		}
	}
	for _, key := range []string{"server.port", "database.dsn", "log.level", "auth.cookie_secure"} {
		if err := v.BindEnv(key, strings.ToUpper(strings.ReplaceAll(key, ".", "_")), "FMS_"+strings.ToUpper(strings.ReplaceAll(key, ".", "_"))); err != nil {
			return c, err
		}
	}
	for _, key := range v.AllKeys() {
		if value := os.Getenv(strings.ToUpper(strings.ReplaceAll(key, ".", "_"))); value != "" {
			v.Set(key, value)
		}
	}
	if err := v.Unmarshal(&c); err != nil {
		return c, fmt.Errorf("config decode: %w", err)
	}
	if err := c.Validate(); err != nil {
		return c, err
	}
	return c, nil
}
