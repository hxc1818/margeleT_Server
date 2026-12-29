package store

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
)

// EmbeddedPG wraps an in-process managed PostgreSQL instance for local dev/tests (no Docker required).
type EmbeddedPG struct {
	pg      *embeddedpostgres.EmbeddedPostgres
	dataDir string
	DSN     string
}

// StartEmbeddedPG launches a local embedded PostgreSQL instance on a free ephemeral port.
func StartEmbeddedPG(baseDir string) (*EmbeddedPG, error) {
	port, err := findFreePort()
	if err != nil {
		return nil, err
	}
	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		return nil, err
	}
	runtimeDir := filepath.Join(absBase, "runtime")
	dataDir := filepath.Join(absBase, "pgdata")
	cacheDir := filepath.Join(absBase, "cache")
	for _, d := range []string{runtimeDir, dataDir, cacheDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return nil, err
		}
	}

	cfg := embeddedpostgres.DefaultConfig().
		Username("postgres").
		Password("postgres").
		Database("margelet").
		Version(embeddedpostgres.V16).
		RuntimePath(runtimeDir).
		DataPath(dataDir).
		BinariesPath(cacheDir).
		Port(uint32(port)).
		StartTimeout(60 * time.Second)

	pg := embeddedpostgres.NewDatabase(cfg)
	if err := pg.Start(); err != nil {
		return nil, fmt.Errorf("embedded-postgres start: %w", err)
	}
	dsn := fmt.Sprintf("postgres://postgres:postgres@127.0.0.1:%d/margelet?sslmode=disable", port)
	return &EmbeddedPG{
		pg:      pg,
		dataDir: absBase,
		DSN:     dsn,
	}, nil
}

// Stop shuts down the embedded PostgreSQL process cleanly.
func (e *EmbeddedPG) Stop() error {
	if e == nil || e.pg == nil {
		return nil
	}
	return e.pg.Stop()
}

func findFreePort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
}
