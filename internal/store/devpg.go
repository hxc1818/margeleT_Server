package store

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"time"

	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
)

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// safePGDir avoids Windows initdb failures when the workspace path contains non-ASCII characters.
func safePGDir(absBase string) string {
	if runtime.GOOS != "windows" || isASCII(absBase) {
		return absBase
	}
	sum := sha256.Sum256([]byte(absBase))
	tag := "pg-" + hex.EncodeToString(sum[:4])
	for _, cand := range []string{os.Getenv("LOCALAPPDATA"), os.TempDir()} {
		if cand != "" && isASCII(cand) {
			return filepath.Join(cand, "margeleT_Server", tag)
		}
	}
	if vol := filepath.VolumeName(absBase); vol != "" && isASCII(vol) {
		return filepath.Join(vol+"\\", "margeleT_pg", tag)
	}
	return filepath.Join("C:\\", "margeleT_pg", tag)
}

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
	pgBase := safePGDir(absBase)
	runtimeDir := filepath.Join(pgBase, "runtime")
	dataDir := filepath.Join(pgBase, "pgdata")
	cacheDir := filepath.Join(pgBase, "cache")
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
		dataDir: pgBase,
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
