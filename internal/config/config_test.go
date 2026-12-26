package config

import "testing"

func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"GOBRIDGE_APP_NAME", "GOBRIDGE_APP_VERSION", "GOBRIDGE_HOST", "GOBRIDGE_PORT", "GOBRIDGE_STORAGE_PATH", "GOBRIDGE_MAX_FILE_SIZE", "GOBRIDGE_MAX_CONCURRENT_FILES", "GIN_MODE"} {
		t.Setenv(k, "")
	}
}

func TestLoadDefaults(t *testing.T) {
	clearEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AppName != "GoBridge" || cfg.AppVersion != "0.1.0" || cfg.Host != "0.0.0.0" || cfg.Port != 8787 {
		t.Errorf("unexpected defaults: %+v", cfg)
	}
	if cfg.MaxFileSize != 2<<30 || cfg.MaxConcurrentFiles != 3 {
		t.Errorf("unexpected limits: %+v", cfg)
	}
	if got := cfg.Addr(); got != "0.0.0.0:8787" {
		t.Errorf("Addr() = %q", got)
	}
}

func TestLoadEnvOverrideAndInvalidPort(t *testing.T) {
	clearEnv(t)
	t.Setenv("GOBRIDGE_PORT", "9999")
	cfg, err := Load()
	if err != nil || cfg.Port != 9999 {
		t.Fatalf("override: cfg=%+v err=%v", cfg, err)
	}
	t.Setenv("GOBRIDGE_PORT", "70000")
	if _, err := Load(); err == nil {
		t.Error("expected error for port 70000")
	}
}
