package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/blob"
	"github.com/hxc1818/margeleT_Server/internal/bootstrap"
	"github.com/hxc1818/margeleT_Server/internal/botapi"
	"github.com/hxc1818/margeleT_Server/internal/bus"
	"github.com/hxc1818/margeleT_Server/internal/config"
	"github.com/hxc1818/margeleT_Server/internal/rpc"
	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/calls"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/crypto"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/transport"
)

func main() {
	logger := log.New(os.Stdout, "[margeleT] ", log.LstdFlags|log.Lmicroseconds)
	cfg := config.Load()

	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		logger.Fatalf("create data dir: %v", err)
	}

	rsaKey, err := loadOrCreateRSA(cfg.RSAKeyPath, logger)
	if err != nil {
		logger.Fatalf("rsa init: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dsn := cfg.DatabaseURL
	var embPG *store.EmbeddedPG
	if dsn == "" {
		logger.Printf("DATABASE_URL not set; starting embedded PostgreSQL in %s", filepath.Join(cfg.DataDir, "embedded-pg"))
		embPG, err = store.StartEmbeddedPG(filepath.Join(cfg.DataDir, "embedded-pg"))
		if err != nil {
			logger.Fatalf("start embedded-postgres: %v", err)
		}
		defer func() { _ = embPG.Stop() }()
		dsn = embPG.DSN
	}

	st, err := store.Open(ctx, dsn)
	if err != nil {
		logger.Fatalf("open store: %v", err)
	}
	defer st.Close()

	bs, err := blob.NewLocalStore(filepath.Join(cfg.DataDir, "storage"))
	if err != nil {
		logger.Fatalf("init blob store: %v", err)
	}

	eb := bus.NewEventBus()
	router := rpc.NewRouter(cfg, st, bs, eb, &rpc.LogCodeSender{Logger: logger}, logger)
	ref, refErr := calls.StartReflector(":32000")
	if refErr != nil {
		ref, refErr = calls.StartReflector(":0")
	}
	if refErr == nil && ref != nil {
		defer ref.Close()
		router.SetReflector(ref)
	}
	stunSrv, stErr := calls.StartSTUNTURN(":3478", cfg.AdvertiseHost)
	if stErr != nil {
		stunSrv, stErr = calls.StartSTUNTURN(":0", cfg.AdvertiseHost)
	}
	if stErr == nil && stunSrv != nil {
		defer stunSrv.Close()
		router.SetSTUNTURN(stunSrv)
	}
	go router.StartScheduler(ctx)
	cov := router.Coverage()

	_, edPriv, _ := ed25519.GenerateKey(rand.Reader)
	mux := http.NewServeMux()
	bootstrap.Mount(mux, []bootstrap.ServerEntry{
		{
			ID:             "local-dc2",
			Name:           cfg.ServerName,
			DCID:           cfg.DCID,
			Host:           cfg.AdvertiseHost,
			Port:           int(cfg.AdvertisePort),
			RSAPublicKey:   rsaKey.PublicPEM,
			RSAFingerprint: rsaKey.Fingerprint,
			TestMode:       cfg.TestMode,
		},
	}, edPriv)
	bootstrap.MountToncenterWS(mux)
	bootstrap.MountDeviceLogs(mux, cfg.DataDir)
	botapi.NewServer(st, eb).Mount(mux)

	httpSrv := &http.Server{Addr: cfg.BootstrapAddr, Handler: mux}
	httpLn, err := net.Listen("tcp", cfg.BootstrapAddr)
	if err != nil {
		logger.Fatalf("listen bootstrap http %s: %v", cfg.BootstrapAddr, err)
	}
	go func() {
		if err := httpSrv.Serve(httpLn); err != nil && err != http.ErrServerClosed {
			logger.Printf("bootstrap http error: %v", err)
		}
	}()

	tcpLn, err := net.Listen("tcp", cfg.MTProtoAddr)
	if err != nil {
		logger.Fatalf("listen mtproto tcp %s: %v", cfg.MTProtoAddr, err)
	}
	mtpSrv := session.NewServer(rsaKey, st, eb, router, logger)
	go func() {
		for {
			rawConn, err := tcpLn.Accept()
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				continue
			}
			go func(c net.Conn) {
				tc, err := transport.AcceptServerConn(c)
				if err != nil {
					_ = c.Close()
					return
				}
				mtpSrv.ServeConn(ctx, tc)
			}(rawConn)
		}
	}()

	fmt.Printf("\n=== margeleT_Server (Layer 237) ===\n")
	fmt.Printf("MTProto TCP  : %s (advertise %s:%d, DC %d)\n", cfg.MTProtoAddr, cfg.AdvertiseHost, cfg.AdvertisePort, cfg.DCID)
	fmt.Printf("Bootstrap    : http://%s/servers.json\n", cfg.BootstrapAddr)
	fmt.Printf("Bot API HTTP : http://%s/bot<token>/<method>\n", cfg.BootstrapAddr)
	if ref != nil {
		fmt.Printf("UDP Reflector: %s:%d\n", cfg.AdvertiseHost, ref.Port())
	}
	if stunSrv != nil {
		fmt.Printf("STUN/TURN    : %s:%d\n", cfg.AdvertiseHost, stunSrv.Port())
	}
	fmt.Printf("RSA Keyprint : %d (0x%016x)\n", rsaKey.Fingerprint, uint64(rsaKey.Fingerprint))
	fmt.Printf("RPC Coverage : %d / %d methods implemented\n\n", cov.Implemented, cov.Total)

	<-ctx.Done()
	logger.Printf("shutting down...")
	_ = tcpLn.Close()
	shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutCtx)
}

func loadOrCreateRSA(path string, logger *log.Logger) (*crypto.ServerRSA, error) {
	if raw, err := os.ReadFile(path); err == nil {
		return crypto.ParseRSAPrivatePEM(raw)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	key, err := crypto.GenerateRSA2048()
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, key.EncodePrivatePEM(), 0o600); err != nil {
		return nil, err
	}
	logger.Printf("generated new RSA-2048 key at %s", path)
	return key, nil
}
