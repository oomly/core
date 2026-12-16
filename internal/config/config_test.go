package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	for _, tc := range []struct {
		name, yaml, env, address, databaseURL, wantError string
	}{
		{name: "defaults and overrides", yaml: "env: local\nhttp:\n  address: ':8080'\n", env: "dev", address: ":9000", databaseURL: "postgres://localhost/oomly"},
		{name: "missing environment", wantError: "ENV is required"},
		{name: "unsupported environment", env: "staging", wantError: `unsupported ENV "staging"`},
		{name: "missing address", env: "prod", wantError: "HTTP_ADDRESS is required"},
		{name: "missing database URL", env: "prod", address: ":8080", wantError: "DATABASE_URL is required"},
		{name: "invalid timeout", env: "prod", address: ":8080", databaseURL: "postgres://localhost/oomly", yaml: "http:\n  timeout: -1s\n", wantError: "http.timeout must be positive"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ENV", tc.env)
			t.Setenv("HTTP_ADDRESS", tc.address)
			t.Setenv("DATABASE_URL", tc.databaseURL)
			path := filepath.Join(t.TempDir(), "config.yaml")
			yaml := tc.yaml
			if yaml == "" {
				yaml = "{}"
			}
			require.NoError(t, os.WriteFile(path, []byte(yaml), 0o600))

			cfg, err := load(path)
			if tc.wantError != "" {
				require.ErrorContains(t, err, tc.wantError)
				return
			}
			require.NoError(t, err)
			require.Equal(t, EnvDevelopment, cfg.Env)
			require.Equal(t, ":9000", cfg.Server.Address)
			require.Equal(t, tc.databaseURL, cfg.DatabaseURL)
			require.Equal(t, 4*time.Second, cfg.Server.Timeout)
			require.Equal(t, time.Minute, cfg.Server.IdleTimeout)
		})
	}
}

func TestLoadMissingConfig(t *testing.T) {
	_, err := load("")
	require.ErrorContains(t, err, "CONFIG_PATH is required")

	_, err = load(filepath.Join(t.TempDir(), "missing.yaml"))
	require.ErrorIs(t, err, os.ErrNotExist)
}
