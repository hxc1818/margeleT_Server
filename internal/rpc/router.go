package rpc

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"strings"

	"github.com/hxc1818/margeleT_Server/internal/ai"
	"github.com/hxc1818/margeleT_Server/internal/blob"
	"github.com/hxc1818/margeleT_Server/internal/bus"
	"github.com/hxc1818/margeleT_Server/internal/config"
	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/calls"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

// CodeSender delivers authentication verification codes (default: logs to stdout/logger + 777000 app message).
type CodeSender interface {
	SendCode(ctx context.Context, phone, code, phoneCodeHash string) error
}

// LogCodeSender logs generated login codes to the server log.
type LogCodeSender struct {
	Logger *log.Logger
}

func (l *LogCodeSender) SendCode(_ context.Context, phone, code, phoneCodeHash string) error {
	logger := l.Logger
	if logger == nil {
		logger = log.Default()
	}
	logger.Printf("[AUTH CODE] phone=%s code=%s hash=%s", phone, code, phoneCodeHash)
	return nil
}

// HandlerFunc handles a decoded TL RPC function.
type HandlerFunc func(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error)

type registeredHandler struct {
	name string
	fn   HandlerFunc
}

// Router dispatches Layer 237 RPC calls to domain handlers.
type Router struct {
	cfg        *config.Config
	store      *store.Store
	blob       blob.BlobStore
	bus        *bus.EventBus
	ai         *ai.Client
	reflector  *calls.Reflector
	sfu        *calls.SFU
	codeSender CodeSender
	logger     *log.Logger
	handlers   map[uint32]registeredHandler
	unimplSeen map[string]bool
}

// NewRouter constructs the RPC router and registers all domain handlers.
func NewRouter(cfg *config.Config, st *store.Store, bs blob.BlobStore, eb *bus.EventBus, cs CodeSender, logger *log.Logger) *Router {
	if logger == nil {
		logger = log.Default()
	}
	if cs == nil {
		cs = &LogCodeSender{Logger: logger}
	}
	r := &Router{
		cfg:        cfg,
		store:      st,
		blob:       bs,
		bus:        eb,
		ai:         ai.NewClientFromEnv(),
		sfu:        calls.NewSFU(),
		codeSender: cs,
		logger:     logger,
		handlers:   make(map[uint32]registeredHandler),
		unimplSeen: make(map[string]bool),
	}
	r.registerHelp()
	r.registerLangpack()
	r.registerAuth()
	r.registerAccount()
	r.registerUsers()
	r.registerContacts()
	r.registerUpdates()
	r.registerMessages()
	r.registerUpload()
	r.registerPhotos()
	r.registerChannels()
	r.registerStories()
	r.registerStickers()
	r.registerChatlists()
	r.registerCommunities()
	r.registerEphemeral()
	r.registerStats()
	r.registerFeed()
	r.registerAccountExt()
	r.registerMessagesSecret()
	r.registerMessagesSocial()
	r.registerMessagesExt()
	r.registerPhone()
	r.registerPayments()
	r.registerWallet()
	r.registerBots()
	r.registerAicompose()
	r.registerSmsjobs()
	return r
}

// SetReflector attaches a running UDP media reflector for 1:1 VoIP call connections.
func (r *Router) SetReflector(ref *calls.Reflector) {
	r.reflector = ref
}

func (r *Router) register(proto tl.Function, fn HandlerFunc) {
	r.handlers[proto.TypeID()] = registeredHandler{
		name: proto.MethodName(),
		fn:   fn,
	}
}

// HandleRPC implements session.RPCHandler.
func (r *Router) HandleRPC(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if h, ok := r.handlers[req.TypeID()]; ok {
		return h.fn(ctx, sc, req)
	}
	method := req.MethodName()
	if !r.unimplSeen[method] {
		r.unimplSeen[method] = true
		r.logger.Printf("[RPC UNIMPLEMENTED] %s (0x%08x)", method, req.TypeID())
	}
	return nil, &session.RPCError{
		Code:    501,
		Message: "NOT_IMPLEMENTED_" + strings.ToUpper(strings.ReplaceAll(method, ".", "_")),
	}
}

func requireAuth(sc *session.SessionContext) (int64, error) {
	if sc == nil || sc.UserID == 0 {
		return 0, &session.RPCError{Code: 401, Message: "AUTH_KEY_UNREGISTERED"}
	}
	return sc.UserID, nil
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
