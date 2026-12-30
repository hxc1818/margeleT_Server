package stickers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestBridgeDisabledModes(t *testing.T) {
	for _, v := range []string{"off", "NONE", "disabled"} {
		b := NewBridge(v, "")
		if b.Enabled() {
			t.Fatalf("expected bridge disabled for %q", v)
		}
		sets, err := b.SearchSets(context.Background(), "cat", false, 10)
		if err != nil || len(sets) != 0 {
			t.Fatalf("disabled SearchSets = (%v, %v)", sets, err)
		}
	}
}

func TestBridgeSearchGetAndSingleflightDownload(t *testing.T) {
	var searchCalls atomic.Int32
	var getCalls atomic.Int32
	var fileCalls atomic.Int32

	webpPayload := append([]byte("RIFF\x20\x00\x00\x00WEBPVP8 "), make([]byte, 16)...)
	tgsPayload := []byte{0x1f, 0x8b, 0x08, 0x00, 0x01, 0x02}
	webmPayload := []byte{0x1a, 0x45, 0xdf, 0xa3, 0x9f, 0x42}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/searchStickerSet":
			searchCalls.Add(1)
			var req struct {
				Query string `json:"query"`
				Kind  string `json:"kind"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			if req.Kind == "custom_emoji" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"ok": true,
					"result": map[string]any{
						"stickerSets": []any{
							map[string]any{
								"name":  "MockEmojiPack",
								"title": "Mock Emoji",
								"kind":  "custom_emoji",
								"type":  "animated",
								"stickers": []any{
									map[string]any{
										"file_id":     "FILE_EMOJI_1",
										"emoji":       "🔥",
										"is_animated": true,
									},
								},
							},
						},
					},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok": true,
				"result": map[string]any{
					"stickerSets": []any{
						map[string]any{
							"name":  "CatVideos",
							"title": "Cute Cats",
							"kind":  "regular",
							"type":  "video",
							"stickers": []any{
								// Intentionally omit file_unique_id to match real /searchStickerSet responses.
								map[string]any{
									"file_id": "FILE_VID_1",
									"emoji":   "🐱",
									"width":   512,
									"height":  384,
									"format":  "video",
									"thumb": map[string]any{
										"file_id": "THUMB_1",
										"width":   320,
										"height":  240,
									},
								},
							},
						},
					},
				},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/getStickerSetByName":
			getCalls.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok": true,
				"result": map[string]any{
					"name":  "StaticPack",
					"title": "Static Pack",
					"kind":  "regular",
					"type":  "static",
					"stickers": []any{
						map[string]any{
							"file_id":        "FILE_STATIC_1",
							"file_unique_id": "UNIQ_STATIC_1",
							"emoji":          "🐾",
							"width":          512,
							"height":         512,
							"format":         "static",
						},
					},
				},
			})
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/file/"):
			fileCalls.Add(1)
			switch {
			case strings.Contains(r.URL.Path, "FILE_VID_1"):
				_, _ = w.Write(webmPayload)
			case strings.Contains(r.URL.Path, "FILE_EMOJI_1"):
				_, _ = w.Write(tgsPayload)
			default:
				_, _ = w.Write(webpPayload)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	b := NewBridge(srv.URL, "")
	if !b.Enabled() {
		t.Fatal("expected bridge enabled")
	}

	// 1. Search regular stickers + verify TTL cache hit on 2nd call.
	sets, err := b.SearchSets(context.Background(), "cat", false, 10)
	if err != nil || len(sets) != 1 {
		t.Fatalf("SearchSets failed: sets=%v err=%v", sets, err)
	}
	if sets[0].ShortName != "CatVideos" || sets[0].Stickers[0].MimeType != "video/webm" || sets[0].Stickers[0].ThumbFileID != "THUMB_1" {
		t.Fatalf("unexpected set metadata: %+v", sets[0])
	}
	if sets[0].ID < idRangeBase || sets[0].ID >= idRangeBase+int64(idRangeMod) {
		t.Fatalf("set ID %d out of bridged range", sets[0].ID)
	}
	_, _ = b.SearchSets(context.Background(), "cat", false, 10)
	if searchCalls.Load() != 1 {
		t.Fatalf("expected SearchSets cache hit (calls=%d, want 1)", searchCalls.Load())
	}

	// 2. Search custom emoji packs.
	eSets, err := b.SearchSets(context.Background(), "fire", true, 5)
	if err != nil || len(eSets) != 1 || !eSets[0].IsEmoji || eSets[0].Stickers[0].MimeType != "application/x-tgsticker" {
		t.Fatalf("emoji SearchSets unexpected: sets=%+v err=%v", eSets, err)
	}

	// 3. GetSetByName + cache hit.
	st, err := b.GetSetByName(context.Background(), "StaticPack")
	if err != nil || st == nil || st.Title != "Static Pack" {
		t.Fatalf("GetSetByName failed: %+v err=%v", st, err)
	}
	_, _ = b.GetSetByName(context.Background(), "StaticPack")
	if getCalls.Load() != 1 {
		t.Fatalf("expected GetSetByName cache hit (calls=%d, want 1)", getCalls.Load())
	}

	// 4. DownloadFile concurrently to verify MIME detection & singleflight.
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			data, mime, err := b.DownloadFile(context.Background(), "FILE_VID_1", "video")
			if err != nil || mime != "video/webm" || len(data) != len(webmPayload) {
				t.Errorf("DownloadFile video unexpected: len=%d mime=%q err=%v", len(data), mime, err)
			}
		}()
	}
	wg.Wait()
	if fileCalls.Load() != 1 {
		t.Fatalf("expected concurrent DownloadFile singleflight (calls=%d, want 1)", fileCalls.Load())
	}

	tgsData, tgsMime, err := b.DownloadFile(context.Background(), "FILE_EMOJI_1", "animated")
	if err != nil || tgsMime != "application/x-tgsticker" || len(tgsData) != len(tgsPayload) {
		t.Fatalf("DownloadFile tgs unexpected: len=%d mime=%q err=%v", len(tgsData), tgsMime, err)
	}
	webpData, webpMime, err := b.DownloadFile(context.Background(), "THUMB_1", "static")
	if err != nil || webpMime != "image/webp" || len(webpData) != len(webpPayload) {
		t.Fatalf("DownloadFile webp unexpected: len=%d mime=%q err=%v", len(webpData), webpMime, err)
	}
}

func TestBridgeSearchFallbackAndTokenFile(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/getStickerSetByName":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"ok":false,"error_code":404,"message":"STICKER_SET_NOT_PUBLIC"}`))
		case "/searchStickerSet":
			var req struct {
				Query string `json:"query"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok": true,
				"result": map[string]any{
					"stickerSets": []any{
						map[string]any{
							"name":  "HiddenSearchPack",
							"title": "Hidden Search Pack",
							"kind":  "regular",
							"stickers": []any{
								map[string]any{"file_id": "FID_H1", "emoji": "😎"},
							},
						},
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	b := NewBridge(srv.URL, "")
	rs, err := b.GetSetByName(context.Background(), "hiddensearchpack")
	if err != nil || rs == nil || rs.ShortName != "HiddenSearchPack" {
		t.Fatalf("expected searchStickerSet fallback match, got rs=%+v err=%v", rs, err)
	}

	tmpFile := filepath.Join(t.TempDir(), "upstream_bot_token.txt")
	if err := os.WriteFile(tmpFile, []byte("  123456:TEST_TOKEN_FROM_FILE \r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	b.SetTokenFile(tmpFile)
	if got := b.effectiveBotToken(); got != "123456:TEST_TOKEN_FROM_FILE" {
		t.Fatalf("effectiveBotToken = %q, want %q", got, "123456:TEST_TOKEN_FROM_FILE")
	}
}

func TestBridgeBotAPIPriorityDirectDownloadAndFileSize(t *testing.T) {
	var fstikGetCalls atomic.Int32
	var fstikFileCalls atomic.Int32
	webpPayload := append([]byte("RIFF\x20\x00\x00\x00WEBPVP8 "), make([]byte, 24)...)

	fstikSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/getStickerSetByName":
			fstikGetCalls.Add(1)
		case strings.HasPrefix(r.URL.Path, "/file/"):
			fstikFileCalls.Add(1)
		}
		http.NotFound(w, r)
	}))
	defer fstikSrv.Close()

	botSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/bot999:MOCK_TOKEN/getStickerSet":
			if r.URL.Query().Get("name") != "Testobjectbig2" {
				http.NotFound(w, r)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok": true,
				"result": map[string]any{
					"name":         "Testobjectbig2",
					"title":        "Тестовый-кун 2 (BIG)",
					"sticker_type": "regular",
					"stickers": []any{
						map[string]any{
							"file_id":        "RAW_BOT_FID_0",
							"file_unique_id": "RAW_BOT_UID_0",
							"emoji":          "👋",
							"width":          512,
							"height":         512,
							"file_size":      51168,
							"thumbnail": map[string]any{
								"file_id":   "RAW_BOT_THUMB_0",
								"width":     320,
								"height":    320,
								"file_size": 25156,
							},
						},
					},
				},
			})
		case "/bot999:MOCK_TOKEN/getFile":
			fid := r.URL.Query().Get("file_id")
			if fid != "RAW_BOT_FID_0" {
				http.NotFound(w, r)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok": true,
				"result": map[string]any{
					"file_path": "stickers/s0.webp",
				},
			})
		case "/file/bot999:MOCK_TOKEN/stickers/s0.webp":
			_, _ = w.Write(webpPayload)
		default:
			http.NotFound(w, r)
		}
	}))
	defer botSrv.Close()

	b := NewBridge(fstikSrv.URL, "999:MOCK_TOKEN")
	b.SetBotAPIBase(botSrv.URL)

	rs, err := b.GetSetByName(context.Background(), "Testobjectbig2")
	if err != nil || rs == nil {
		t.Fatalf("GetSetByName failed: rs=%+v err=%v", rs, err)
	}
	if fstikGetCalls.Load() != 0 {
		t.Fatalf("expected zero fstik /getStickerSetByName calls when Bot API prioritized, got %d", fstikGetCalls.Load())
	}
	if len(rs.Stickers) != 1 {
		t.Fatalf("got %d stickers, want 1", len(rs.Stickers))
	}
	st := rs.Stickers[0]
	if st.FileSize != 51168 {
		t.Fatalf("FileSize = %d, want 51168", st.FileSize)
	}
	if st.ThumbFileSize != 25156 || st.ThumbWidth != 320 || st.ThumbHeight != 320 {
		t.Fatalf("thumb meta = (%dx%d size=%d), want 320x320 size=25156", st.ThumbWidth, st.ThumbHeight, st.ThumbFileSize)
	}
	if !strings.HasPrefix(st.FileID, BotFileIDPrefix) {
		t.Fatalf("FileID = %q, want %q prefix", st.FileID, BotFileIDPrefix)
	}
	if !strings.HasPrefix(st.ThumbFileID, BotFileIDPrefix) {
		t.Fatalf("ThumbFileID = %q, want %q prefix", st.ThumbFileID, BotFileIDPrefix)
	}
	if wantDocID := StableDocID("Testobjectbig2", "RAW_BOT_FID_0", "RAW_BOT_UID_0"); st.DocID != wantDocID {
		t.Fatalf("DocID = %d, want %d (computed before tgbot: prefix)", st.DocID, wantDocID)
	}

	data, mime, err := b.DownloadFile(context.Background(), st.FileID, "static")
	if err != nil {
		t.Fatalf("DownloadFile failed: %v", err)
	}
	if mime != "image/webp" || len(data) != len(webpPayload) {
		t.Fatalf("DownloadFile got mime=%q len=%d, want image/webp len=%d", mime, len(data), len(webpPayload))
	}
	if fstikFileCalls.Load() != 0 {
		t.Fatalf("expected zero fstik /file/ calls for tgbot: file_id, got %d", fstikFileCalls.Load())
	}
}
