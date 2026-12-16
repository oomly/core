package config_test

import (
	"oomly/internal/config"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	for _, tc := range []struct {
		name, yaml, env, address, databaseURL, wantError string
	}{
		{name: "defaults and overrides", yaml: "env: local\nhttp:\n  address: ':8080'\n", env: "dev", address: ":9000", databaseURL: "postgres://localhost/oomly"},
		{name: "missing environment", wantError: "ENV is required"},
		{name: "unsupported environment", env: "staging", wantError: `unsupported ENV "staging"`},
		{name: "missing address", env: "prod", wantError: "HTTP_ADDRESS is required"},
		{name: "missing database URL", env: "prod", address: ":8080", wantError: "DATABASE_URL is required"},
		{name: "invalid timeout", yaml: "http:\n  timeout: -1s\n", env: "prod", address: ":8080", databaseURL: "postgres://localhost/oomly", wantError: "http.timeout must be positive"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(dir, "config.yaml")
			yaml := tc.yaml
			if yaml == "" {
				yaml = "{}"
			}
			require.NoError(t, os.WriteFile(path, []byte(yaml), 0o600))
			t.Setenv("CONFIG_PATH", path)
			t.Setenv("ENV", tc.env)
			t.Setenv("HTTP_ADDRESS", tc.address)
			t.Setenv("DATABASE_URL", tc.databaseURL)

			cfg, err := config.Load()
			if tc.wantError != "" {
				require.ErrorContains(t, err, tc.wantError)
				return
			}
			require.NoError(t, err)
			require.Equal(t, config.EnvDevelopment, cfg.Env)
			require.Equal(t, ":9000", cfg.Server.Address)
			require.Equal(t, tc.databaseURL, cfg.DatabaseURL)
			require.Equal(t, 4*time.Second, cfg.Server.Timeout)
			require.Equal(t, time.Minute, cfg.Server.IdleTimeout)
		})
	}
}

func TestLoadMissingConfig(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("CONFIG_PATH", "")
	_, err := config.Load()
	require.ErrorContains(t, err, "CONFIG_PATH is required")

	t.Setenv("CONFIG_PATH", filepath.Join(dir, "missing.yaml"))
	_, err = config.Load()
	require.ErrorIs(t, err, os.ErrNotExist)
}
