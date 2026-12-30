package stickers

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	DefaultBridgeURL  = "https://api.fstik.app"
	defaultBotAPIBase = "https://api.telegram.org"
	BotFileIDPrefix   = "tgbot:"
	cacheTTL          = 10 * time.Minute
	idRangeBase       = int64(800_000_000_000)
	idRangeMod        = uint64(100_000_000_000)
)

// RemoteSticker describes one sticker item returned by an upstream Telegram pack bridge.
type RemoteSticker struct {
	DocID         int64
	FileID        string
	FileUniqueID  string
	Emoticon      string
	Width         int32
	Height        int32
	FileSize      int64
	Format        string // "static", "animated", "video"
	MimeType      string // "image/webp", "application/x-tgsticker", "video/webm"
	IsAnimated    bool
	IsVideo       bool
	IsEmoji       bool
	ThumbFileID   string
	ThumbWidth    int32
	ThumbHeight   int32
	ThumbFileSize int64
}

// RemoteSet describes a resolved Telegram sticker or custom-emoji pack.
type RemoteSet struct {
	ID         int64
	AccessHash int64
	ShortName  string
	Title      string
	IsEmoji    bool
	IsMask     bool
	Stickers   []RemoteSticker
}

type cacheEntry[T any] struct {
	value     T
	expiresAt time.Time
}

type downloadCall struct {
	done chan struct{}
	data []byte
	mime string
	err  error
}

// Bridge queries a public Telegram sticker directory (api.fstik.app by default)
// and optional Bot API fallback, with TTL caching and singleflight downloads.
type Bridge struct {
	baseURL    string
	botToken   string
	botAPIBase string
	tokenFile  string
	enabled    bool

	metaClient *http.Client
	fileClient *http.Client

	mu          sync.Mutex
	searchCache map[string]cacheEntry[[]RemoteSet]
	setCache    map[string]cacheEntry[*RemoteSet]
	inflight    map[string]*downloadCall
	warnedUnpub map[string]bool
}

func defaultUpstreamTokenFile() string {
	dataDir := strings.TrimSpace(os.Getenv("MARGELET_DATA_DIR"))
	if dataDir == "" {
		if localApp := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); localApp != "" {
			dataDir = filepath.Join(localApp, "margeleT_Server", "data")
		}
	}
	if dataDir == "" {
		return ""
	}
	return filepath.Join(dataDir, "upstream_bot_token.txt")
}

// NewBridgeFromEnv creates a Bridge configured from MARGELET_STICKER_BRIDGE_URL
// and optional MARGELET_UPSTREAM_BOT_TOKEN (or <MARGELET_DATA_DIR>/upstream_bot_token.txt).
func NewBridgeFromEnv() *Bridge {
	rawURL := strings.TrimSpace(os.Getenv("MARGELET_STICKER_BRIDGE_URL"))
	botToken := strings.TrimSpace(os.Getenv("MARGELET_UPSTREAM_BOT_TOKEN"))
	b := NewBridge(rawURL, botToken)
	if b != nil && b.enabled {
		b.tokenFile = defaultUpstreamTokenFile()
	}
	return b
}

// SetTokenFile overrides the fallback file path read when MARGELET_UPSTREAM_BOT_TOKEN is unset.
func (b *Bridge) SetTokenFile(path string) {
	if b == nil {
		return
	}
	b.mu.Lock()
	b.tokenFile = strings.TrimSpace(path)
	b.mu.Unlock()
}

// SetBotAPIBase overrides the Telegram Bot API base URL (used for testing).
func (b *Bridge) SetBotAPIBase(base string) {
	if b == nil {
		return
	}
	b.mu.Lock()
	b.botAPIBase = strings.TrimRight(strings.TrimSpace(base), "/")
	b.mu.Unlock()
}

func (b *Bridge) effectiveBotAPIBase() string {
	if b == nil {
		return defaultBotAPIBase
	}
	b.mu.Lock()
	base := b.botAPIBase
	b.mu.Unlock()
	if base != "" {
		return base
	}
	return defaultBotAPIBase
}

// HasBotToken reports whether an upstream Bot API token is configured or readable.
func (b *Bridge) HasBotToken() bool {
	return b != nil && b.effectiveBotToken() != ""
}

func (b *Bridge) effectiveBotToken() string {
	if b == nil {
		return ""
	}
	if tok := strings.TrimSpace(b.botToken); tok != "" {
		return tok
	}
	if tok := strings.TrimSpace(os.Getenv("MARGELET_UPSTREAM_BOT_TOKEN")); tok != "" {
		return tok
	}
	b.mu.Lock()
	tf := b.tokenFile
	b.mu.Unlock()
	if tf != "" {
		if raw, err := os.ReadFile(tf); err == nil {
			if tok := strings.TrimSpace(string(raw)); tok != "" {
				return tok
			}
		}
	}
	return ""
}

// NewBridge constructs a Bridge with explicit baseURL and optional Bot API token.
// Passing baseURL of "off", "none", or "disabled" disables all remote HTTP calls.
func NewBridge(baseURL, botToken string) *Bridge {
	baseURL = strings.TrimSpace(baseURL)
	switch strings.ToLower(baseURL) {
	case "off", "none", "disabled":
		return &Bridge{enabled: false}
	case "":
		baseURL = DefaultBridgeURL
	}
	baseURL = strings.TrimRight(baseURL, "/")

	transport := &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		MaxIdleConns:        32,
		IdleConnTimeout:     60 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
	}
	return &Bridge{
		baseURL:  baseURL,
		botToken: strings.TrimSpace(botToken),
		enabled:  true,
		metaClient: &http.Client{
			Transport: transport,
			Timeout:   15 * time.Second,
		},
		fileClient: &http.Client{
			Transport: transport,
			Timeout:   25 * time.Second,
		},
		searchCache: make(map[string]cacheEntry[[]RemoteSet]),
		setCache:    make(map[string]cacheEntry[*RemoteSet]),
		inflight:    make(map[string]*downloadCall),
		warnedUnpub: make(map[string]bool),
	}
}

// Enabled reports whether remote upstream lookups are enabled.
func (b *Bridge) Enabled() bool {
	return b != nil && b.enabled
}

// StableSetID deterministically maps a pack short name into [800_000_000_000, 899_999_999_999].
func StableSetID(shortName string) int64 {
	sum := sha256.Sum256([]byte("margelet-set:" + strings.ToLower(strings.TrimSpace(shortName))))
	v := binary.BigEndian.Uint64(sum[:8]) % idRangeMod
	return idRangeBase + int64(v)
}

// StableDocID deterministically maps a sticker item into [800_000_000_000, 899_999_999_999].
func StableDocID(setName, fileID, fileUniqueID string) int64 {
	key := strings.TrimSpace(fileUniqueID)
	if key == "" {
		key = strings.TrimSpace(fileID)
	}
	sum := sha256.Sum256([]byte("margelet-doc:" + strings.ToLower(strings.TrimSpace(setName)) + ":" + key))
	v := binary.BigEndian.Uint64(sum[:8]) % idRangeMod
	return idRangeBase + int64(v)
}

// StableAccessHash returns a deterministic non-zero access hash for an entity ID.
func StableAccessHash(id int64) int64 {
	ah := id ^ 0x51a7c3d91b2e4f05
	if ah == 0 {
		ah = 0x51a7c3d91b2e4f05
	}
	return ah
}

type fstikThumb struct {
	FileID   string `json:"file_id"`
	Width    int32  `json:"width"`
	Height   int32  `json:"height"`
	FileSize int64  `json:"file_size"`
}

type fstikSticker struct {
	FileID       string      `json:"file_id"`
	FileUniqueID string      `json:"file_unique_id"`
	Emoji        string      `json:"emoji"`
	Width        int32       `json:"width"`
	Height       int32       `json:"height"`
	FileSize     int64       `json:"file_size"`
	Format       string      `json:"format"`
	IsAnimated   bool        `json:"is_animated"`
	IsVideo      bool        `json:"is_video"`
	Thumb        *fstikThumb `json:"thumb"`
	Thumbnail    *fstikThumb `json:"thumbnail"`
}

type fstikSet struct {
	ID       string         `json:"id"`
	Name     string         `json:"name"`
	Title    string         `json:"title"`
	Type     string         `json:"type"`
	Kind     string         `json:"kind"`
	Stickers []fstikSticker `json:"stickers"`
}

type fstikSearchEnvelope struct {
	OK     bool `json:"ok"`
	Result struct {
		StickerSets []fstikSet `json:"stickerSets"`
	} `json:"result"`
}

// SearchSets queries upstream Telegram sticker packs matching query.
func (b *Bridge) SearchSets(ctx context.Context, query string, isEmoji bool, limit int) ([]RemoteSet, error) {
	if !b.Enabled() {
		return nil, nil
	}
	if limit <= 0 || limit > 30 {
		limit = 15
	}
	q := strings.TrimSpace(query)
	cacheKey := fmt.Sprintf("%v|%s|%d", isEmoji, strings.ToLower(q), limit)

	now := time.Now()
	b.mu.Lock()
	if ce, ok := b.searchCache[cacheKey]; ok && now.Before(ce.expiresAt) {
		out := append([]RemoteSet(nil), ce.value...)
		b.mu.Unlock()
		return out, nil
	}
	b.mu.Unlock()

	payload := map[string]any{
		"query": q,
		"limit": limit,
	}
	if isEmoji {
		payload["kind"] = "custom_emoji"
	}
	var env fstikSearchEnvelope
	if err := b.postJSON(ctx, b.baseURL+"/searchStickerSet", payload, &env); err != nil {
		return nil, err
	}
	if !env.OK {
		return nil, errors.New("sticker bridge returned ok=false on searchStickerSet")
	}

	sets := make([]RemoteSet, 0, len(env.Result.StickerSets))
	b.mu.Lock()
	for _, raw := range env.Result.StickerSets {
		rs := normalizeFstikSet(raw)
		if rs.ShortName == "" || len(rs.Stickers) == 0 {
			continue
		}
		if isEmoji && !rs.IsEmoji {
			continue
		}
		sets = append(sets, rs)
		cp := rs
		b.setCache[strings.ToLower(rs.ShortName)] = cacheEntry[*RemoteSet]{
			value:     &cp,
			expiresAt: time.Now().Add(cacheTTL),
		}
	}
	b.searchCache[cacheKey] = cacheEntry[[]RemoteSet]{
		value:     append([]RemoteSet(nil), sets...),
		expiresAt: time.Now().Add(cacheTTL),
	}
	b.mu.Unlock()
	return sets, nil
}

var reTmeOGTitle = regexp.MustCompile(`(?is)<meta\s+(?:property|name)=["'](?:og|twitter):title["']\s+content=["']([^"']+)["']`)

func (b *Bridge) probeTmeStickerTitle(ctx context.Context, short string) string {
	if b == nil || b.metaClient == nil || b.baseURL != DefaultBridgeURL {
		return ""
	}
	pctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	u := "https://t.me/addstickers/" + url.PathEscape(short)
	req, err := http.NewRequestWithContext(pctx, http.MethodGet, u, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "MargeleT-StickerBridge/1.0")
	resp, err := b.metaClient.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 128<<10))
	if err != nil {
		return ""
	}
	m := reTmeOGTitle.FindSubmatch(body)
	if len(m) < 2 {
		return ""
	}
	title := html.UnescapeString(strings.TrimSpace(string(m[1])))
	title = strings.TrimPrefix(title, "Add sticker set ")
	title = strings.TrimPrefix(title, "Add emoji set ")
	title = strings.TrimSuffix(title, " on Telegram")
	return strings.TrimSpace(title)
}

// GetSetByName resolves a Telegram sticker pack by its short_name (e.g. "Animals").
func (b *Bridge) GetSetByName(ctx context.Context, shortName string) (*RemoteSet, error) {
	if !b.Enabled() {
		return nil, nil
	}
	short := strings.TrimSpace(shortName)
	if short == "" {
		return nil, nil
	}
	cacheKey := strings.ToLower(short)
	now := time.Now()
	b.mu.Lock()
	if ce, ok := b.setCache[cacheKey]; ok && now.Before(ce.expiresAt) {
		cp := *ce.value
		b.mu.Unlock()
		return &cp, nil
	}
	b.mu.Unlock()

	tok := b.effectiveBotToken()
	b.mu.Lock()
	customBotBase := strings.TrimSpace(b.botAPIBase) != ""
	b.mu.Unlock()
	preferBotAPI := tok != "" && (b.baseURL == DefaultBridgeURL || customBotBase)

	var botErr error
	if preferBotAPI {
		var rs *RemoteSet
		rs, botErr = b.getSetFromBotAPI(ctx, tok, short)
		if botErr == nil && rs != nil {
			return b.cacheSet(cacheKey, rs), nil
		}
	}

	var rawEnv struct {
		OK     bool            `json:"ok"`
		Result json.RawMessage `json:"result"`
	}
	err := b.postJSON(ctx, b.baseURL+"/getStickerSetByName", map[string]any{"name": short}, &rawEnv)
	if err == nil && rawEnv.OK && len(rawEnv.Result) > 0 {
		var fs fstikSet
		if uErr := json.Unmarshal(rawEnv.Result, &fs); uErr == nil && fs.Name != "" {
			rs := normalizeFstikSet(fs)
			return b.cacheSet(cacheKey, &rs), nil
		}
		var wrapped struct {
			StickerSet fstikSet `json:"stickerSet"`
		}
		if uErr := json.Unmarshal(rawEnv.Result, &wrapped); uErr == nil && wrapped.StickerSet.Name != "" {
			rs := normalizeFstikSet(wrapped.StickerSet)
			return b.cacheSet(cacheKey, &rs), nil
		}
	}

	// Fallback 1: searchStickerSet sometimes indexes packs missed by getStickerSetByName.
	if foundSets, sErr := b.SearchSets(ctx, short, false, 15); sErr == nil {
		for i := range foundSets {
			if strings.EqualFold(foundSets[i].ShortName, short) {
				return b.cacheSet(cacheKey, &foundSets[i]), nil
			}
		}
	}

	// Fallback 2: official Bot API getStickerSet resolves unlisted packs (e.g. t.me/addstickers/Testobjectbig2).
	if !preferBotAPI && tok != "" {
		rs, fallbackErr := b.getSetFromBotAPI(ctx, tok, short)
		if fallbackErr == nil && rs != nil {
			return b.cacheSet(cacheKey, rs), nil
		}
		if err == nil {
			err = fallbackErr
		}
	} else if tok == "" {
		b.mu.Lock()
		alreadyWarned := b.warnedUnpub[cacheKey]
		if !alreadyWarned {
			b.warnedUnpub[cacheKey] = true
		}
		tf := b.tokenFile
		b.mu.Unlock()
		if !alreadyWarned {
			if title := b.probeTmeStickerTitle(ctx, short); title != "" {
				hint := tf
				if hint == "" {
					hint = "data/upstream_bot_token.txt"
				}
				log.Printf("[STICKER BRIDGE] official pack %q (%q) is not public on fstik.app; configure MARGELET_UPSTREAM_BOT_TOKEN or %s to fetch unlisted Telegram packs", short, title, hint)
			}
		}
	}
	if err == nil && botErr != nil {
		err = botErr
	}
	return nil, err
}

func (b *Bridge) cacheSet(key string, rs *RemoteSet) *RemoteSet {
	b.mu.Lock()
	cp := *rs
	b.setCache[key] = cacheEntry[*RemoteSet]{
		value:     &cp,
		expiresAt: time.Now().Add(cacheTTL),
	}
	b.mu.Unlock()
	out := *rs
	return &out
}

type botStickerSetResp struct {
	OK     bool `json:"ok"`
	Result struct {
		Name        string         `json:"name"`
		Title       string         `json:"title"`
		StickerType string         `json:"sticker_type"`
		Stickers    []fstikSticker `json:"stickers"`
	} `json:"result"`
}

func (b *Bridge) getSetFromBotAPI(ctx context.Context, botToken, short string) (*RemoteSet, error) {
	u := fmt.Sprintf("%s/bot%s/getStickerSet?name=%s",
		b.effectiveBotAPIBase(), url.PathEscape(botToken), url.QueryEscape(short))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := b.metaClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bot getStickerSet HTTP %d", resp.StatusCode)
	}
	var out botStickerSetResp
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&out); err != nil {
		return nil, err
	}
	if !out.OK || out.Result.Name == "" {
		return nil, errors.New("bot getStickerSet returned ok=false")
	}
	kind := out.Result.StickerType
	if kind == "" {
		kind = "regular"
	}
	fs := fstikSet{
		Name:     out.Result.Name,
		Title:    out.Result.Title,
		Kind:     kind,
		Stickers: out.Result.Stickers,
	}
	rs := normalizeFstikSet(fs)
	for i := range rs.Stickers {
		if rs.Stickers[i].FileID != "" && !strings.HasPrefix(rs.Stickers[i].FileID, BotFileIDPrefix) {
			rs.Stickers[i].FileID = BotFileIDPrefix + rs.Stickers[i].FileID
		}
		if rs.Stickers[i].ThumbFileID != "" && !strings.HasPrefix(rs.Stickers[i].ThumbFileID, BotFileIDPrefix) {
			rs.Stickers[i].ThumbFileID = BotFileIDPrefix + rs.Stickers[i].ThumbFileID
		}
	}
	return &rs, nil
}

// DownloadFile fetches a sticker or thumb asset bytes with singleflight deduplication.
func (b *Bridge) DownloadFile(ctx context.Context, fileID, format string) ([]byte, string, error) {
	if !b.Enabled() || strings.TrimSpace(fileID) == "" {
		return nil, "", errors.New("sticker bridge disabled or empty fileID")
	}
	ext, wantMime := extAndMimeForFormat(format)
	flightKey := fileID + "|" + ext

	b.mu.Lock()
	if call, ok := b.inflight[flightKey]; ok {
		b.mu.Unlock()
		select {
		case <-call.done:
			return call.data, call.mime, call.err
		case <-ctx.Done():
			return nil, "", ctx.Err()
		}
	}
	call := &downloadCall{done: make(chan struct{})}
	b.inflight[flightKey] = call
	b.mu.Unlock()

	data, mime, err := b.fetchFileBytes(ctx, fileID, ext, wantMime)
	call.data = data
	call.mime = mime
	call.err = err
	close(call.done)

	b.mu.Lock()
	delete(b.inflight, flightKey)
	b.mu.Unlock()

	return data, mime, err
}

func (b *Bridge) fetchFileBytes(ctx context.Context, fileID, ext, wantMime string) ([]byte, string, error) {
	if strings.HasPrefix(fileID, BotFileIDPrefix) {
		rawID := strings.TrimPrefix(fileID, BotFileIDPrefix)
		tok := b.effectiveBotToken()
		if tok == "" {
			return nil, "", errors.New("sticker bridge upstream bot token not configured")
		}
		data, ct, err := b.fetchFileFromBotAPI(ctx, tok, rawID)
		if err != nil {
			return nil, "", err
		}
		return data, detectStickerMime(data, ct, wantMime), nil
	}
	u := fmt.Sprintf("%s/file/%s/sticker.%s", b.baseURL, url.PathEscape(fileID), ext)
	data, ct, err := b.httpGetBytes(ctx, u)
	if err != nil {
		if tok := b.effectiveBotToken(); tok != "" {
			rawID := strings.TrimPrefix(fileID, BotFileIDPrefix)
			if botData, botCT, botErr := b.fetchFileFromBotAPI(ctx, tok, rawID); botErr == nil {
				data, ct, err = botData, botCT, nil
			}
		}
	}
	if err != nil {
		return nil, "", err
	}
	mime := detectStickerMime(data, ct, wantMime)
	return data, mime, nil
}

func (b *Bridge) fetchFileFromBotAPI(ctx context.Context, botToken, fileID string) ([]byte, string, error) {
	apiBase := b.effectiveBotAPIBase()
	u := fmt.Sprintf("%s/bot%s/getFile?file_id=%s",
		apiBase, url.PathEscape(botToken), url.QueryEscape(fileID))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := b.metaClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("bot getFile HTTP %d", resp.StatusCode)
	}
	var out struct {
		OK     bool `json:"ok"`
		Result struct {
			FilePath string `json:"file_path"`
		} `json:"result"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return nil, "", err
	}
	if !out.OK || out.Result.FilePath == "" {
		return nil, "", errors.New("bot getFile empty file_path")
	}
	dlURL := fmt.Sprintf("%s/file/bot%s/%s",
		apiBase, url.PathEscape(botToken), strings.TrimLeft(out.Result.FilePath, "/"))
	return b.httpGetBytes(ctx, dlURL)
}

func (b *Bridge) httpGetBytes(ctx context.Context, targetURL string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", "MargeleT-StickerBridge/1.0")
	resp, err := b.fileClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("sticker bridge GET %s HTTP %d", targetURL, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, "", err
	}
	if len(data) == 0 {
		return nil, "", errors.New("sticker bridge returned empty file")
	}
	return data, resp.Header.Get("Content-Type"), nil
}

func (b *Bridge) postJSON(ctx context.Context, targetURL string, body any, dst any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "MargeleT-StickerBridge/1.0")
	resp, err := b.metaClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("sticker bridge POST %s HTTP %d: %s", targetURL, resp.StatusCode, strings.TrimSpace(string(snippet)))
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(dst)
}

func normalizeFstikSet(raw fstikSet) RemoteSet {
	short := strings.TrimSpace(raw.Name)
	setID := StableSetID(short)
	title := strings.TrimSpace(raw.Title)
	if title == "" {
		title = short
	}
	isEmoji := strings.EqualFold(raw.Kind, "custom_emoji")
	isMask := strings.EqualFold(raw.Kind, "mask")
	seenDoc := make(map[int64]bool, len(raw.Stickers))
	items := make([]RemoteSticker, 0, len(raw.Stickers))
	for _, st := range raw.Stickers {
		if strings.TrimSpace(st.FileID) == "" {
			continue
		}
		format := strings.ToLower(strings.TrimSpace(st.Format))
		if format == "" {
			switch {
			case st.IsAnimated:
				format = "animated"
			case st.IsVideo:
				format = "video"
			case raw.Type != "":
				format = strings.ToLower(strings.TrimSpace(raw.Type))
			default:
				format = "static"
			}
		}
		isAnim := st.IsAnimated || format == "animated"
		isVid := st.IsVideo || format == "video"
		_, mime := extAndMimeForFormat(format)
		w, h := st.Width, st.Height
		if w <= 0 {
			if isEmoji {
				w = 100
			} else {
				w = 512
			}
		}
		if h <= 0 {
			if isEmoji {
				h = 100
			} else {
				h = 512
			}
		}
		emo := strings.TrimSpace(st.Emoji)
		if emo == "" {
			emo = "😀"
		}
		docID := StableDocID(short, st.FileID, st.FileUniqueID)
		for seenDoc[docID] {
			docID++
		}
		seenDoc[docID] = true

		var thumbID string
		var thumbW, thumbH int32
		var thumbSize int64
		th := st.Thumb
		if th == nil {
			th = st.Thumbnail
		}
		if th != nil && strings.TrimSpace(th.FileID) != "" {
			thumbID = strings.TrimSpace(th.FileID)
			thumbW = th.Width
			thumbH = th.Height
			thumbSize = th.FileSize
		}
		items = append(items, RemoteSticker{
			DocID:         docID,
			FileID:        strings.TrimSpace(st.FileID),
			FileUniqueID:  strings.TrimSpace(st.FileUniqueID),
			Emoticon:      emo,
			Width:         w,
			Height:        h,
			FileSize:      st.FileSize,
			Format:        format,
			MimeType:      mime,
			IsAnimated:    isAnim,
			IsVideo:       isVid,
			IsEmoji:       isEmoji,
			ThumbFileID:   thumbID,
			ThumbWidth:    thumbW,
			ThumbHeight:   thumbH,
			ThumbFileSize: thumbSize,
		})
	}
	return RemoteSet{
		ID:         setID,
		AccessHash: StableAccessHash(setID),
		ShortName:  short,
		Title:      title,
		IsEmoji:    isEmoji,
		IsMask:     isMask,
		Stickers:   items,
	}
}

func extAndMimeForFormat(format string) (string, string) {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "animated", "tgs", "application/x-tgsticker":
		return "tgs", "application/x-tgsticker"
	case "video", "webm", "video/webm":
		return "webm", "video/webm"
	default:
		return "webp", "image/webp"
	}
}

func detectStickerMime(data []byte, contentType, wantMime string) string {
	if len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		return "image/webp"
	}
	if len(data) >= 4 && data[0] == 0x1a && data[1] == 0x45 && data[2] == 0xdf && data[3] == 0xa3 {
		return "video/webm"
	}
	if len(data) >= 2 && data[0] == 0x1f && data[1] == 0x8b {
		return "application/x-tgsticker"
	}
	ct := strings.ToLower(strings.TrimSpace(contentType))
	switch {
	case strings.Contains(ct, "webp"):
		return "image/webp"
	case strings.Contains(ct, "webm"):
		return "video/webm"
	case strings.Contains(ct, "tgsticker"), strings.Contains(ct, "gzip"):
		return "application/x-tgsticker"
	}
	if wantMime != "" {
		return wantMime
	}
	return "image/webp"
}
