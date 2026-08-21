package server

// Source marker: server.New

import (
	"company-share/internal/config"
	"os"
	"testing"
	"time"
)

// HTTPServer and App.New carry server timeout configuration into net/http.
func TestAppPropagatesReadAndWriteTimeouts(t *testing.T) {
	dbFile := t.TempDir() + "/app.db"
	cfg := &config.Config{Server: config.ServerConfig{Port: "0", ReadTimeout: 7, WriteTimeout: 11}, Database: config.DatabaseConfig{Type: "sqlite", DSN: dbFile}, JWT: config.JWTConfig{Secret: "secret", ExpireHours: 1}, Log: config.LogConfig{Level: "error", Format: "console"}}
	app, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Shutdown()
	if app.httpSrv.srv.ReadTimeout != 7*time.Second || app.httpSrv.srv.WriteTimeout != 11*time.Second {
		t.Fatalf("HTTP 超时未按配置传递: read=%s write=%s", app.httpSrv.srv.ReadTimeout, app.httpSrv.srv.WriteTimeout)
	}
	_ = os.Remove(dbFile)
}
