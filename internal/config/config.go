package config

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

type Config struct {
	AppName    string
	AppVersion string
	Host       string
	Port       int
	GinMode    string
	Window     bool // open the desktop WebView2 window (Windows release build); GOBRIDGE_WINDOW=0 for headless/browser mode
	TLS        bool // serve HTTPS with AES-256-GCM; GOBRIDGE_TLS=0 for plain HTTP debugging

	StoragePath string
	StatePath   string

	MaxFileSize        int64 // bytes
	MaxConcurrentFiles int

	SessionTTL    time.Duration
	AdvertiseHost string // IP/hostname placed in pairing QR URLs; empty = auto-detect LAN IP
	MDNS          bool
}

// version is the build version injected via -ldflags "-X gobridge/internal/config.version=...".
var version = "0.1.0"

func Load() (Config, error) {
	cfg := Config{
		AppName:     fromEnv("GOBRIDGE_APP_NAME", "GoBridge"),
		AppVersion:  fromEnv("GOBRIDGE_APP_VERSION", version),
		Host:        fromEnv("GOBRIDGE_HOST", "0.0.0.0"),
		GinMode:     fromEnv("GIN_MODE", "release"),
		StoragePath: fromEnv("GOBRIDGE_STORAGE_PATH", defaultStoragePath()),
		StatePath:   fromEnv("GOBRIDGE_STATE_PATH", defaultStatePath()),

		MaxFileSize:        2 << 30, // 2 GiB
		MaxConcurrentFiles: 3,

		SessionTTL:    720 * time.Hour, // 30 days
		AdvertiseHost: fromEnv("GOBRIDGE_ADVERTISE_HOST", ""),
		MDNS:          true,
		Window:        true,
		TLS:           true,
	}

	if os.Getenv("GOBRIDGE_STATE_PATH") == "" {
		cfg.StatePath = filepath.Join(filepath.Dir(cfg.StoragePath), "state.json")
	}

	if v := os.Getenv("GOBRIDGE_MDNS"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return Config{}, fmt.Errorf("GOBRIDGE_MDNS: %w", err)
		}
		cfg.MDNS = b
	}

	if v := os.Getenv("GOBRIDGE_WINDOW"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return Config{}, fmt.Errorf("GOBRIDGE_WINDOW: %w", err)
		}
		cfg.Window = b
	}

	if v := os.Getenv("GOBRIDGE_TLS"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return Config{}, fmt.Errorf("GOBRIDGE_TLS: %w", err)
		}
		cfg.TLS = b
	}

	if v := os.Getenv("GOBRIDGE_SESSION_TTL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("GOBRIDGE_SESSION_TTL: %w", err)
		}
		cfg.SessionTTL = d
	}

	if v := os.Getenv("GOBRIDGE_PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("GOBRIDGE_PORT: %w", err)
		}
		cfg.Port = p
	} else {
		cfg.Port = 8787
	}
	if v := os.Getenv("GOBRIDGE_MAX_FILE_SIZE"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return Config{}, fmt.Errorf("GOBRIDGE_MAX_FILE_SIZE: %w", err)
		}
		cfg.MaxFileSize = n
	}
	if v := os.Getenv("GOBRIDGE_MAX_CONCURRENT_FILES"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("GOBRIDGE_MAX_CONCURRENT_FILES: %w", err)
		}
		cfg.MaxConcurrentFiles = n
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Addr() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

func (c Config) validate() error {
	if c.AppName == "" || c.AppVersion == "" || c.Host == "" || c.StoragePath == "" || c.StatePath == "" {
		return fmt.Errorf("app name, version, host, storage path and state path must not be empty")
	}
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("invalid port %d", c.Port)
	}
	if c.MaxFileSize <= 0 {
		return fmt.Errorf("max file size must be > 0")
	}
	if c.MaxConcurrentFiles <= 0 {
		return fmt.Errorf("max concurrent files must be > 0")
	}
	if c.SessionTTL <= 0 {
		return fmt.Errorf("session TTL must be > 0")
	}
	switch c.GinMode {
	case "debug", "release", "test":
	default:
		return fmt.Errorf("invalid GIN_MODE %q", c.GinMode)
	}
	return nil
}

// defaultStoragePath is %LOCALAPPDATA%\GoBridge\files (fallback ./data off Windows).
func defaultStoragePath() string {
	if v := os.Getenv("LOCALAPPDATA"); v != "" {
		return filepath.Join(v, "GoBridge", "files")
	}
	return "data"
}

// defaultStatePath is state.json next to the storage root (sibling of files/).
func defaultStatePath() string {
	if v := os.Getenv("LOCALAPPDATA"); v != "" {
		return filepath.Join(v, "GoBridge", "state.json")
	}
	return filepath.Join(filepath.Dir(defaultStoragePath()), "state.json")
}

func fromEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
