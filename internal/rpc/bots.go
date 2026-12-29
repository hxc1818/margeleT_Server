package rpc

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerBots() {
	r.register(&tl.BotsSendCustomRequestRequest{}, r.botsSendCustomRequest)
	r.register(&tl.BotsAnswerWebhookJSONQueryRequest{}, r.botsBoolOK)
	r.register(&tl.BotsSetBotCommandsRequest{}, r.botsSetBotCommands)
	r.register(&tl.BotsResetBotCommandsRequest{}, r.botsBoolOK)
	r.register(&tl.BotsGetBotCommandsRequest{}, r.botsGetBotCommands)
	r.register(&tl.BotsSetBotMenuButtonRequest{}, r.botsBoolOK)
	r.register(&tl.BotsGetBotMenuButtonRequest{}, r.botsGetBotMenuButton)
	r.register(&tl.BotsSetBotBroadcastDefaultAdminRightsRequest{}, r.botsBoolOK)
	r.register(&tl.BotsSetBotGroupDefaultAdminRightsRequest{}, r.botsBoolOK)
	r.register(&tl.BotsSetBotInfoRequest{}, r.botsBoolOK)
	r.register(&tl.BotsGetBotInfoRequest{}, r.botsGetBotInfo)
	r.register(&tl.BotsReorderUsernamesRequest{}, r.botsBoolOK)
	r.register(&tl.BotsToggleUsernameRequest{}, r.botsBoolOK)
	r.register(&tl.BotsCanSendMessageRequest{}, r.botsBoolOK)
	r.register(&tl.BotsAllowSendMessageRequest{}, r.botsEmptyUpdates)
	r.register(&tl.BotsInvokeWebViewCustomMethodRequest{}, r.botsInvokeWebViewCustomMethod)
	r.register(&tl.BotsGetPopularAppBotsRequest{}, r.botsGetPopularAppBots)
	r.register(&tl.BotsAddPreviewMediaRequest{}, r.botsPreviewMedia)
	r.register(&tl.BotsEditPreviewMediaRequest{}, r.botsPreviewMedia)
	r.register(&tl.BotsDeletePreviewMediaRequest{}, r.botsBoolOK)
	r.register(&tl.BotsReorderPreviewMediasRequest{}, r.botsBoolOK)
	r.register(&tl.BotsGetPreviewInfoRequest{}, r.botsGetPreviewInfo)
	r.register(&tl.BotsGetPreviewMediasRequest{}, r.botsGetPreviewMedias)
	r.register(&tl.BotsUpdateUserEmojiStatusRequest{}, r.botsBoolOK)
	r.register(&tl.BotsToggleUserEmojiStatusPermissionRequest{}, r.botsBoolOK)
	r.register(&tl.BotsCheckDownloadFileParamsRequest{}, r.botsBoolOK)
	r.register(&tl.BotsGetAdminedBotsRequest{}, r.botsGetAdminedBots)
	r.register(&tl.BotsUpdateStarRefProgramRequest{}, r.botsUpdateStarRefProgram)
	r.register(&tl.BotsSetCustomVerificationRequest{}, r.botsBoolOK)
	r.register(&tl.BotsGetBotRecommendationsRequest{}, r.botsGetBotRecommendations)
	r.register(&tl.BotsCheckUsernameRequest{}, r.botsCheckUsername)
	r.register(&tl.BotsCreateBotRequest{}, r.botsCreateBot)
	r.register(&tl.BotsExportBotTokenRequest{}, r.botsExportBotToken)
	r.register(&tl.BotsRequestWebViewButtonRequest{}, r.botsRequestWebViewButton)
	r.register(&tl.BotsGetRequestedWebViewButtonRequest{}, r.botsGetRequestedWebViewButton)
	r.register(&tl.BotsGetAccessSettingsRequest{}, r.botsGetAccessSettings)
	r.register(&tl.BotsEditAccessSettingsRequest{}, r.botsBoolOK)
	r.register(&tl.BotsSetJoinChatResultsRequest{}, r.botsBoolOK)
	r.register(&tl.BotsAddUsernameRequest{}, r.botsBoolOK)
	r.register(&tl.BotsRemoveUsernameRequest{}, r.botsBoolOK)
	r.register(&tl.BotsSetBotSettingsRequest{}, r.botsSetBotSettings)
	r.register(&tl.BotsGetProfileWidgetQueryAnswerRequest{}, r.botsGetProfileWidgetQueryAnswer)
	r.register(&tl.BotsEditProfileWidgetDataRequest{}, r.botsBoolOK)
	r.register(&tl.BotsEditProfileWidgetChatDataRequest{}, r.botsBoolOK)
	r.register(&tl.BotsGetProfileWidgetPublicDataRequest{}, r.botsGetProfileWidgetPublicData)
}

func (r *Router) botsBoolOK(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return tl.FromBool(true), nil
}

func (r *Router) botsEmptyUpdates(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) botsSendCustomRequest(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.DataJSON{Data: `{"ok":true}`}, nil
}

func (r *Router) botsInvokeWebViewCustomMethod(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.DataJSON{Data: `{"ok":true}`}, nil
}

func (r *Router) botsSetBotCommands(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.BotsSetBotCommandsRequest)
	var list []map[string]string
	for _, c := range in.Commands {
		if bc, ok := c.(*tl.BotCommand); ok {
			list = append(list, map[string]string{"command": bc.Command, "description": bc.Description})
		}
	}
	_ = r.store.SetBotCommands(ctx, uid, list)
	return tl.FromBool(true), nil
}

func (r *Router) botsGetBotCommands(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	var items []tl.BotCommandClass
	if b, _ := r.store.GetBotByUserID(ctx, uid); b != nil && len(b.CommandsJSON) > 0 {
		var saved []struct {
			Command     string `json:"command"`
			Description string `json:"description"`
		}
		_ = json.Unmarshal(b.CommandsJSON, &saved)
		for _, s := range saved {
			items = append(items, &tl.BotCommand{Command: s.Command, Description: s.Description})
		}
	}
	return &tl.VectorObject[tl.BotCommandClass]{Items: items}, nil
}

func (r *Router) botsGetBotMenuButton(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.BotMenuButtonDefault{}, nil
}

func (r *Router) botsGetBotInfo(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.BotsGetBotInfoRequest)
	botID, _ := resolveInputUserID(sc, in.Bot)
	u, _ := r.store.GetUserByID(ctx, botID)
	name := "Bot"
	if u != nil {
		name = u.FirstName
	}
	about, desc := "", ""
	if b, _ := r.store.GetBotByUserID(ctx, botID); b != nil {
		about = b.About
		desc = b.Description
	}
	return &tl.BotsBotInfo{Name: name, About: about, Description: desc}, nil
}

func (r *Router) botsGetPopularAppBots(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.BotsPopularAppBots{}, nil
}

func (r *Router) botsPreviewMedia(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.BotPreviewMedia{Date: int32(time.Now().Unix()), Media: &tl.MessageMediaEmpty{}}, nil
}

func (r *Router) botsGetPreviewInfo(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.BotsPreviewInfo{LangCodes: []string{"en"}}, nil
}

func (r *Router) botsGetPreviewMedias(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.BotPreviewMediaClass]{}, nil
}

func (r *Router) botsGetAdminedBots(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	ids, _ := r.store.ListAdminedBots(ctx, uid)
	rows, _ := r.store.GetUsersByIDs(ctx, ids)
	out := make([]tl.UserClass, 0, len(rows))
	for _, u := range rows {
		out = append(out, r.userToTL(ctx, u, uid))
	}
	return &tl.VectorObject[tl.UserClass]{Items: out}, nil
}

func (r *Router) botsUpdateStarRefProgram(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.BotsUpdateStarRefProgramRequest)
	botID, _ := resolveInputUserID(sc, in.Bot)
	return &tl.StarRefProgram{BotId: botID, CommissionPermille: in.CommissionPermille}, nil
}

func (r *Router) botsGetBotRecommendations(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.UsersUsers{}, nil
}

func (r *Router) botsCheckUsername(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.BotsCheckUsernameRequest)
	u, _ := r.store.GetUserByUsername(ctx, in.Username)
	return tl.FromBool(u == nil), nil
}

func (r *Router) botsCreateBot(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.BotsCreateBotRequest)
	ownerID := uid
	if mid, err := resolveInputUserID(sc, in.ManagerId); err == nil && mid != 0 {
		ownerID = mid
	}
	u, _, err := r.store.CreateBotUser(ctx, ownerID, in.Name, in.Username)
	if err != nil {
		return nil, &session.RPCError{Code: 400, Message: "USERNAME_OCCUPIED"}
	}
	return r.userToTL(ctx, u, uid), nil
}

func (r *Router) botsExportBotToken(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.BotsExportBotTokenRequest)
	botID, _ := resolveInputUserID(sc, in.Bot)
	b, _ := r.store.GetBotByUserID(ctx, botID)
	if b == nil {
		return nil, &session.RPCError{Code: 400, Message: "BOT_INVALID"}
	}
	return &tl.BotsExportedBotToken{Token: b.Token}, nil
}

func (r *Router) botsRequestWebViewButton(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.BotsRequestedButton{WebappReqId: randomHex(8)}, nil
}

func (r *Router) botsGetRequestedWebViewButton(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.KeyboardButton{Text: "Open App", Type: &tl.ButtonTypeDefault{}}, nil
}

func (r *Router) botsGetAccessSettings(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.BotsAccessSettings{}, nil
}

func (r *Router) botsSetBotSettings(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.BotsSetBotSettingsRequest)
	botID, _ := resolveInputUserID(sc, in.Bot)
	u, _ := r.store.GetUserByID(ctx, botID)
	return r.userToTL(ctx, u, uid), nil
}

func (r *Router) botsGetProfileWidgetQueryAnswer(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesBotWidgetQueryAnswer{}, nil
}

func (r *Router) botsGetProfileWidgetPublicData(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.MessagesWidgetPublicDataNotModified{Period: 60}, nil
}

// handleBotMessageDelivery queues incoming messages into bot_updates and triggers @BotFather / @Stickers built-in responses.
func (r *Router) handleBotMessageDelivery(ctx context.Context, senderID int64, targetUser *store.UserRow, text string, msgID int32) {
	if targetUser == nil || (!targetUser.IsBot && targetUser.Username == nil) {
		return
	}
	if targetUser.IsBot {
		_, _ = r.store.EnqueueBotUpdate(ctx, targetUser.ID, map[string]any{
			"message": map[string]any{
				"message_id": msgID,
				"from":       map[string]any{"id": senderID},
				"chat":       map[string]any{"id": senderID, "type": "private"},
				"text":       text,
				"date":       time.Now().Unix(),
			},
		})
	}
	if targetUser.Username == nil {
		return
	}
	uname := strings.ToLower(*targetUser.Username)
	var reply string
	switch uname {
	case "botfather":
		fields := strings.Fields(strings.TrimSpace(text))
		if len(fields) == 0 || fields[0] == "/start" || fields[0] == "/help" {
			reply = "I can help you create and manage Telegram bots.\nCommands:\n/newbot <name> <username>\n/mybots"
		} else if fields[0] == "/newbot" && len(fields) >= 3 {
			_, botRow, err := r.store.CreateBotUser(ctx, senderID, fields[1], fields[2])
			if err != nil {
				reply = "Sorry, that bot username is already taken."
			} else {
				reply = fmt.Sprintf("Done! Congratulations on your new bot @%s.\nUse this token to access the HTTP API:\n%s", fields[2], botRow.Token)
			}
		} else if fields[0] == "/mybots" {
			ids, _ := r.store.ListAdminedBots(ctx, senderID)
			reply = fmt.Sprintf("You own %d bot(s). Use bots.getAdminedBots or HTTP Bot API.", len(ids))
		}
	case "stickers":
		reply = "Stickers Bot ready! Use stickers.* RPCs or send sticker packs directly."
	}
	if reply != "" {
		_, recRes, err := r.store.SendDirectMessage(ctx, targetUser.ID, senderID, time.Now().UnixNano(), reply, "", nil, nil, 0,
			func(ownerID int64, m store.MessageRow, pts int32) ([]byte, error) {
				return tl.Marshal(&tl.UpdateNewMessage{Message: r.messageRowToTL(m), Pts: pts, PtsCount: 1})
			})
		if err == nil && recRes != nil && r.bus != nil {
			r.bus.PublishToUser(senderID, 0, &tl.Updates{
				Updates: []tl.UpdateClass{&tl.UpdateNewMessage{Message: r.messageRowToTL(recRes.Msg), Pts: recRes.PTS, PtsCount: 1}},
				Users:   []tl.UserClass{r.userToTL(ctx, targetUser, senderID)},
				Date:    int32(time.Now().Unix()),
			})
		}
	}
}
