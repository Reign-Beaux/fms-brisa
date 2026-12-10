package source

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "config."+name+".yaml"), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("dev", "server:\n  port: 8091\ndatabase:\n  dsn: postgres://test%40host\nlog:\n  level: debug\nauth:\n  cookie_secure: true\n")
	write("other", "server:\n  port: 9001\ndatabase:\n  dsn: other\n")
	t.Setenv("ENV", "")
	t.Setenv("APP_ENV", "")
	c, err := Load(dir)
	if err != nil || c.Server.Port != 8091 || c.Database.DSN != "postgres://test%40host" || !c.Auth.CookieSecure {
		t.Fatalf("%+v %v", c, err)
	}
	t.Setenv("APP_ENV", "other")
	c, err = Load(dir)
	if err != nil || c.Server.Port != 9001 {
		t.Fatalf("%+v %v", c, err)
	}
	t.Setenv("FMS_SERVER_PORT", "9000")
	t.Setenv("FMS_DATABASE_DSN", "override")
	c, err = Load(dir)
	if err != nil || c.Server.Port != 9000 || c.Database.DSN != "override" {
		t.Fatalf("%+v %v", c, err)
	}
	t.Setenv("SERVER_PORT", "8000")
	t.Setenv("DATABASE_DSN", "plain")
	c, err = Load(dir)
	if err != nil || c.Server.Port != 8000 || c.Database.DSN != "plain" {
		t.Fatalf("%+v %v", c, err)
	}
}
func TestInvalid(t *testing.T) {
	for _, tc := range []struct{ name, yaml, want string }{{"port", "database:\n  dsn: x\n", "server.port"}, {"dsn", "server:\n  port: 3\n", "database.dsn"}, {"range", "server:\n  port: 65536\ndatabase:\n  dsn: x\n", "server.port"}, {"number", "server:\n  port: abc\ndatabase:\n  dsn: x\n", "port"}, {"log", "server:\n  port: 3\ndatabase:\n  dsn: x\nlog:\n  level: bad\n", "log.level"}, {"yaml", "[bad", "config"}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ENV", "")
			t.Setenv("APP_ENV", "")
			d := t.TempDir()
			if err := os.WriteFile(filepath.Join(d, "config.dev.yaml"), []byte(tc.yaml), 0600); err != nil {
				t.Fatal(err)
			}
			_, err := Load(d)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("%v", err)
			}
		})
	}
	t.Setenv("ENV", "missing")
	_, err := Load(t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "config.missing.yaml") {
		t.Fatal(err)
	}
}
