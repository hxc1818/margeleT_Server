package botapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/bus"
	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

// Server implements a Telegram Bot HTTP API (/bot<token>/<method>) backed by the main Store and EventBus.
type Server struct {
	store *store.Store
	bus   *bus.EventBus
}

// NewServer constructs an HTTP Bot API handler.
func NewServer(st *store.Store, eb *bus.EventBus) *Server {
	return &Server{store: st, bus: eb}
}

// Mount registers `/bot<token>/<method>` routing onto mux alongside `/servers.json` and `/healthz`.
func (s *Server) Mount(mux *http.ServeMux) {
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/bot") {
			s.handle(w, r)
			return
		}
		http.NotFound(w, r)
	})
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.handle(w, r)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeOK(w http.ResponseWriter, res any) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "result": res})
}

func writeErr(w http.ResponseWriter, code int, desc string) {
	writeJSON(w, code, map[string]any{"ok": false, "error_code": code, "description": desc})
}

func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/")
	if !strings.HasPrefix(path, "bot") {
		writeErr(w, 404, "Not Found")
		return
	}
	rest := strings.TrimPrefix(path, "bot")
	slash := strings.IndexByte(rest, '/')
	if slash <= 0 || slash+1 >= len(rest) {
		writeErr(w, 404, "Not Found")
		return
	}
	token := rest[:slash]
	method := strings.ToLower(rest[slash+1:])

	var botUID int64
	if err := s.store.QueryBotByToken(r.Context(), token, &botUID); err != nil || botUID == 0 {
		writeErr(w, 401, "Unauthorized")
		return
	}
	params := parseParams(r)

	switch method {
	case "getme":
		u, err := s.store.GetUserByID(r.Context(), botUID)
		if err != nil || u == nil {
			writeErr(w, 404, "Bot not found")
			return
		}
		uname := ""
		if u.Username != nil {
			uname = *u.Username
		}
		writeOK(w, map[string]any{
			"id":         u.ID,
			"is_bot":     true,
			"first_name": u.FirstName,
			"username":   uname,
		})
	case "sendmessage":
		chatID := parseInt64Param(params["chat_id"])
		text := fmt.Sprint(params["text"])
		if params["text"] == nil {
			text = ""
		}
		if chatID == 0 {
			writeErr(w, 400, "Bad Request: chat_id is empty")
			return
		}
		pt, pid := classifyChatID(chatID)
		msgID, err := s.deliverFromBot(r.Context(), botUID, pt, pid, text)
		if err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		writeOK(w, map[string]any{
			"message_id": msgID,
			"date":       time.Now().Unix(),
			"chat":       map[string]any{"id": chatID, "type": "private"},
			"text":       text,
		})
	case "getupdates":
		offset := parseInt64Param(params["offset"])
		limit := int(parseInt64Param(params["limit"]))
		rows, err := s.store.ListBotUpdates(r.Context(), botUID, offset, limit)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		out := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			var payload map[string]any
			_ = json.Unmarshal(row.PayloadJSON, &payload)
			if payload == nil {
				payload = map[string]any{}
			}
			payload["update_id"] = row.UpdateID
			out = append(out, payload)
		}
		writeOK(w, out)
	case "setwebhook":
		url := ""
		if v, ok := params["url"]; ok && v != nil {
			url = fmt.Sprint(v)
		}
		if err := s.store.SetBotWebhook(r.Context(), botUID, url); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeOK(w, true)
	case "deletewebhook":
		_ = s.store.SetBotWebhook(r.Context(), botUID, "")
		writeOK(w, true)
	case "getwebhookinfo":
		b, _ := s.store.GetBotByUserID(r.Context(), botUID)
		url := ""
		if b != nil {
			url = b.WebhookURL
		}
		writeOK(w, map[string]any{"url": url, "has_custom_certificate": false, "pending_update_count": 0})
	case "answercallbackquery":
		writeOK(w, true)
	case "editmessagetext":
		msgID := int32(parseInt64Param(params["message_id"]))
		text := fmt.Sprint(params["text"])
		chatID := parseInt64Param(params["chat_id"])
		if msgID > 0 && chatID != 0 {
			_, _, _ = s.store.EditMessage(r.Context(), chatID, msgID, text)
		}
		writeOK(w, map[string]any{"message_id": msgID, "text": text})
	case "deletemessage":
		msgID := int32(parseInt64Param(params["message_id"]))
		chatID := parseInt64Param(params["chat_id"])
		if msgID > 0 && chatID != 0 {
			_, _ = s.store.DeleteMessages(r.Context(), chatID, []int32{msgID})
		}
		writeOK(w, true)
	case "getchat":
		chatID := parseInt64Param(params["chat_id"])
		if u, _ := s.store.GetUserByID(r.Context(), chatID); u != nil {
			writeOK(w, map[string]any{"id": u.ID, "type": "private", "first_name": u.FirstName})
			return
		}
		writeOK(w, map[string]any{"id": chatID, "type": "group"})
	default:
		writeErr(w, 404, "Method not found: "+method)
	}
}

func (s *Server) deliverFromBot(ctx context.Context, botUID int64, pt int16, pid int64, text string) (int32, error) {
	if pt != store.PeerTypeUser {
		return 1, nil
	}
	rnd := time.Now().UnixNano()
	_, recRes, err := s.store.SendDirectMessage(ctx, botUID, pid, rnd, text, "", nil, nil, 0,
		func(ownerID int64, m store.MessageRow, pts int32) ([]byte, error) {
			return tl.Marshal(&tl.UpdateNewMessage{
				Message: &tl.Message{
					Out:     m.Out,
					Id:      m.MsgID,
					FromId:  &tl.PeerUser{UserId: m.FromID},
					PeerId:  &tl.PeerUser{UserId: m.PeerID},
					Date:    int32(m.Date.Unix()),
					Message: m.Message,
				},
				Pts:      pts,
				PtsCount: 1,
			})
		})
	if err != nil {
		return 0, err
	}
	if recRes != nil {
		if s.bus != nil {
			s.bus.PublishToUser(pid, 0, &tl.Updates{
				Updates: []tl.UpdateClass{&tl.UpdateNewMessage{
					Message: &tl.Message{
						Id:      recRes.Msg.MsgID,
						FromId:  &tl.PeerUser{UserId: botUID},
						PeerId:  &tl.PeerUser{UserId: botUID},
						Date:    int32(recRes.Msg.Date.Unix()),
						Message: recRes.Msg.Message,
					},
					Pts:      recRes.PTS,
					PtsCount: 1,
				}},
				Date: int32(time.Now().Unix()),
			})
		}
		return recRes.Msg.MsgID, nil
	}
	return 1, nil
}

func parseParams(r *http.Request) map[string]any {
	out := map[string]any{}
	for k, v := range r.URL.Query() {
		if len(v) > 0 {
			out[k] = v[0]
		}
	}
	if r.Body != nil {
		body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if len(body) > 0 {
			if strings.Contains(r.Header.Get("Content-Type"), "application/json") || body[0] == '{' {
				_ = json.Unmarshal(body, &out)
			} else if r.Method == http.MethodPost {
				_ = r.ParseForm()
				for k, v := range r.PostForm {
					if len(v) > 0 {
						out[k] = v[0]
					}
				}
			}
		}
	}
	return out
}

func parseInt64Param(v any) int64 {
	switch x := v.(type) {
	case float64:
		return int64(x)
	case int64:
		return x
	case string:
		n, _ := strconv.ParseInt(x, 10, 64)
		return n
	default:
		return 0
	}
}

func classifyChatID(id int64) (int16, int64) {
	if id < 0 {
		return store.PeerTypeChat, -id
	}
	return store.PeerTypeUser, id
}
