package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/RinatGazizullin/searchive/backend/internal/infrastructure/config"
)

func TestLoadFromDotEnv(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	content := "DATABASE_URL=postgres://user:1234@localhost:5432/searchive\nDATABASE_SCHEMA=searchive\nDB_MAX_CONNS=8\n"
	if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
		t.Fatalf("write env: %v", err)
	}

	t.Setenv("DATABASE_URL", "")
	_ = os.Unsetenv("DATABASE_URL")
	_ = os.Unsetenv("DATABASE_SCHEMA")
	_ = os.Unsetenv("DB_MAX_CONNS")

	cfg, err := config.Load(envPath)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.DatabaseSchema != "searchive" || cfg.DBMaxConns != 8 {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}
