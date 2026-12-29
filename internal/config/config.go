package config

import (
	"os"
	"strconv"
)

// Config holds server runtime configuration.
type Config struct {
	MTProtoAddr   string
	BootstrapAddr string
	AdvertiseHost string
	AdvertisePort int32
	DCID          int32
	DatabaseURL   string
	DataDir       string
	RSAKeyPath    string
	ServerName    string
	TestMode      bool
}

// Load reads Config from environment variables with local-dev defaults.
func Load() *Config {
	port := 4430
	if v := os.Getenv("MARGELET_ADVERTISE_PORT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			port = n
		}
	}
	dcID := 2
	if v := os.Getenv("MARGELET_DC_ID"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			dcID = n
		}
	}
	return &Config{
		MTProtoAddr:   envOr("MARGELET_MTPROTO_ADDR", ":4430"),
		BootstrapAddr: envOr("MARGELET_BOOTSTRAP_ADDR", ":8080"),
		AdvertiseHost: envOr("MARGELET_ADVERTISE_HOST", "127.0.0.1"),
		AdvertisePort: int32(port),
		DCID:          int32(dcID),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		DataDir:       envOr("MARGELET_DATA_DIR", "data"),
		RSAKeyPath:    envOr("MARGELET_RSA_KEY", "data/server_rsa.pem"),
		ServerName:    envOr("MARGELET_SERVER_NAME", "margeleT Local Server"),
		TestMode:      os.Getenv("MARGELET_TEST_MODE") == "1",
	}
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
