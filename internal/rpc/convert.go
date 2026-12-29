package rpc

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) userToTL(ctx context.Context, u *store.UserRow, viewerID int64) tl.UserClass {
	if u == nil {
		return &tl.UserEmpty{Id: 0}
	}
	var photo tl.UserProfilePhotoClass = &tl.UserProfilePhotoEmpty{}
	if u.PhotoID != 0 {
		photo = &tl.UserProfilePhoto{
			PhotoId: u.PhotoID,
			DcId:    r.cfg.DCID,
		}
	}
	var status tl.UserStatusClass = &tl.UserStatusOffline{WasOnline: int32(u.LastSeenAt.Unix())}
	if u.OnlineExpiresAt.After(time.Now()) {
		status = &tl.UserStatusOnline{Expires: int32(u.OnlineExpiresAt.Unix())}
	}
	if u.IsSupport {
		status = &tl.UserStatusEmpty{}
	}
	var phonePtr *string
	if u.ID == viewerID || u.Phone != nil && *u.Phone != "" {
		// In self-hosted mode return phone to self and contacts; for non-contacts keep empty unless self.
		if u.ID == viewerID {
			phonePtr = u.Phone
		}
	}
	isSelf := u.ID == viewerID
	return &tl.User{
		Self:       isSelf,
		Contact:    !isSelf && u.Phone != nil,
		Support:    u.IsSupport,
		Verified:   u.IsVerified,
		Premium:    u.IsPremium,
		Bot:        u.IsBot,
		Id:         u.ID,
		AccessHash: tl.Ptr(u.AccessHash),
		FirstName:  tl.Ptr(u.FirstName),
		LastName:   tl.Ptr(u.LastName),
		Username:   u.Username,
		Phone:      phonePtr,
		Photo:      photo,
		Status:     status,
	}
}

func (r *Router) chatToTL(c *store.ChatRow, count int32) tl.ChatClass {
	if c == nil {
		return &tl.ChatEmpty{Id: 0}
	}
	return &tl.Chat{
		Id:                c.ID,
		Title:             c.Title,
		Photo:             &tl.ChatPhotoEmpty{},
		ParticipantsCount: count,
		Date:              int32(c.Date.Unix()),
		Version:           c.Version,
		Deactivated:       c.Deactivated,
	}
}

func (r *Router) channelToTL(c *store.ChannelRow, count int32, isCreator bool) tl.ChatClass {
	if c == nil {
		return &tl.ChatEmpty{Id: 0}
	}
	var adminRights tl.ChatAdminRightsClass
	if isCreator {
		adminRights = &tl.ChatAdminRights{
			ChangeInfo: true, PostMessages: true, EditMessages: true, DeleteMessages: true,
			BanUsers: true, InviteUsers: true, PinMessages: true, AddAdmins: true,
			ManageCall: true, Other: true, ManageTopics: true, PostStories: true,
			EditStories: true, DeleteStories: true,
		}
	}
	return &tl.Channel{
		Creator:            isCreator,
		Broadcast:          c.Broadcast,
		Megagroup:          c.Megagroup,
		Gigagroup:          c.Gigagroup,
		Forum:              c.Forum,
		Signatures:         c.Signatures,
		SlowmodeEnabled:    c.SlowmodeSeconds > 0,
		Noforwards:         c.NoForwards,
		JoinToSend:         c.JoinToSend,
		JoinRequest:        c.JoinRequest,
		Autotranslation:    false,
		Id:                 c.ID,
		AccessHash:         tl.Ptr(c.AccessHash),
		Title:              c.Title,
		Username:           c.Username,
		Photo:              &tl.ChatPhotoEmpty{},
		Date:               int32(c.Date.Unix()),
		AdminRights:        adminRights,
		ParticipantsCount:  tl.Ptr(count),
		SendPaidMessagesStars: tl.Ptr(c.PaidMessagesStars),
	}
}

func resolveInputChannelID(ch tl.InputChannelClass) (int64, error) {
	switch v := ch.(type) {
	case *tl.InputChannel:
		return v.ChannelId, nil
	case *tl.InputChannelFromMessage:
		return v.ChannelId, nil
	default:
		return 0, &session.RPCError{Code: 400, Message: "CHANNEL_INVALID"}
	}
}

func (r *Router) channelMessageToTL(m store.ChannelMessageRow, ch *store.ChannelRow) tl.MessageClass {
	var fromID tl.PeerClass
	if m.FromID != 0 {
		fromID = &tl.PeerUser{UserId: m.FromID}
	} else {
		fromID = &tl.PeerChannel{ChannelId: m.ChannelID}
	}
	var replyTo tl.MessageReplyHeaderClass
	if m.ReplyToMsgID > 0 {
		replyTo = &tl.MessageReplyHeader{ReplyToMsgId: tl.Ptr(m.ReplyToMsgID)}
	}
	isPost := ch != nil && ch.Broadcast
	return &tl.Message{
		Post:     isPost,
		Pinned:   m.Pinned,
		Id:       m.MsgID,
		FromId:   fromID,
		PeerId:   &tl.PeerChannel{ChannelId: m.ChannelID},
		ReplyTo:  replyTo,
		Date:     int32(m.Date.Unix()),
		Message:  m.Message,
		Views:    tl.Ptr(m.Views),
		Forwards: tl.Ptr(m.Forwards),
	}
}

func peerToTL(peerType int16, peerID int64) tl.PeerClass {
	switch peerType {
	case store.PeerTypeChat:
		return &tl.PeerChat{ChatId: peerID}
	case store.PeerTypeChannel:
		return &tl.PeerChannel{ChannelId: peerID}
	default:
		return &tl.PeerUser{UserId: peerID}
	}
}

func resolveInputPeer(sc *session.SessionContext, peer tl.InputPeerClass) (int16, int64, error) {
	switch p := peer.(type) {
	case *tl.InputPeerSelf:
		return store.PeerTypeUser, sc.UserID, nil
	case *tl.InputPeerUser:
		return store.PeerTypeUser, p.UserId, nil
	case *tl.InputPeerUserFromMessage:
		return store.PeerTypeUser, p.UserId, nil
	case *tl.InputPeerChat:
		return store.PeerTypeChat, p.ChatId, nil
	case *tl.InputPeerChannel:
		return store.PeerTypeChannel, p.ChannelId, nil
	case *tl.InputPeerChannelFromMessage:
		return store.PeerTypeChannel, p.ChannelId, nil
	default:
		return 0, 0, &session.RPCError{Code: 400, Message: "PEER_ID_INVALID"}
	}
}

func resolveInputUserID(sc *session.SessionContext, u tl.InputUserClass) (int64, error) {
	switch v := u.(type) {
	case *tl.InputUserSelf:
		return sc.UserID, nil
	case *tl.InputUser:
		return v.UserId, nil
	case *tl.InputUserFromMessage:
		return v.UserId, nil
	default:
		return 0, &session.RPCError{Code: 400, Message: "USER_ID_INVALID"}
	}
}

type storedPollOption struct {
	Option []byte `json:"option"`
	Text   string `json:"text"`
}

type storedMediaMeta struct {
	FileID       int64              `json:"file_id"`
	AccessHash   int64              `json:"access_hash"`
	FileRef      []byte             `json:"file_ref"`
	MimeType     string             `json:"mime_type"`
	FileName     string             `json:"file_name"`
	Size         int64              `json:"size"`
	Width        int32              `json:"width"`
	Height       int32              `json:"height"`
	DCID         int32              `json:"dc_id"`
	Date         int32              `json:"date"`
	PollID       int64              `json:"poll_id,omitempty"`
	PollQuestion string             `json:"poll_question,omitempty"`
	PollAnswers  []storedPollOption `json:"poll_answers,omitempty"`
	PollMulti    bool               `json:"poll_multi,omitempty"`
	PollQuiz     bool               `json:"poll_quiz,omitempty"`
}

func fileRowToPhoto(f *store.FileRow) *tl.Photo {
	w := f.Width
	h := f.Height
	if w <= 0 {
		w = 800
	}
	if h <= 0 {
		h = 600
	}
	dc := f.DCID
	if dc == 0 {
		dc = 2
	}
	return &tl.Photo{
		Id:            f.ID,
		AccessHash:    f.AccessHash,
		FileReference: f.FileReference,
		Date:          int32(f.CreatedAt.Unix()),
		Sizes: []tl.PhotoSizeClass{
			&tl.PhotoSize{Type: "m", W: w, H: h, Size: int32(f.Size)},
			&tl.PhotoSize{Type: "x", W: w, H: h, Size: int32(f.Size)},
		},
		DcId: dc,
	}
}

func fileRowToDocument(f *store.FileRow) *tl.Document {
	dc := f.DCID
	if dc == 0 {
		dc = 2
	}
	var attrs []tl.DocumentAttributeClass
	if f.FileName != "" {
		attrs = append(attrs, &tl.DocumentAttributeFilename{FileName: f.FileName})
	}
	if f.Width > 0 && f.Height > 0 {
		attrs = append(attrs, &tl.DocumentAttributeImageSize{W: f.Width, H: f.Height})
	}
	return &tl.Document{
		Id:            f.ID,
		AccessHash:    f.AccessHash,
		FileReference: f.FileReference,
		Date:          int32(f.CreatedAt.Unix()),
		MimeType:      f.MimeType,
		Size:          f.Size,
		DcId:          dc,
		Attributes:    attrs,
	}
}

func (r *Router) messageRowToTL(m store.MessageRow) tl.MessageClass {
	var fromID tl.PeerClass
	if m.FromID != 0 {
		fromID = &tl.PeerUser{UserId: m.FromID}
	}
	if m.MediaType == "service" {
		var svc struct {
			ActionTL string `json:"action_tl"`
		}
		if err := json.Unmarshal(m.MediaJSON, &svc); err == nil && svc.ActionTL != "" {
			if raw, derr := base64.StdEncoding.DecodeString(svc.ActionTL); derr == nil {
				if obj, uerr := tl.Unmarshal(raw); uerr == nil {
					if act, ok := obj.(tl.MessageActionClass); ok {
						return &tl.MessageService{
							Out:    m.Out,
							Id:     m.MsgID,
							FromId: fromID,
							PeerId: peerToTL(m.PeerType, m.PeerID),
							Date:   int32(m.Date.Unix()),
							Action: act,
						}
					}
				}
			}
		}
	}

	var media tl.MessageMediaClass
	if m.MediaType == "photo" {
		var meta storedMediaMeta
		if err := json.Unmarshal(m.MediaJSON, &meta); err == nil && meta.FileID != 0 {
			media = &tl.MessageMediaPhoto{
				Photo: &tl.Photo{
					Id:            meta.FileID,
					AccessHash:    meta.AccessHash,
					FileReference: meta.FileRef,
					Date:          meta.Date,
					Sizes:         []tl.PhotoSizeClass{&tl.PhotoSize{Type: "x", W: meta.Width, H: meta.Height, Size: int32(meta.Size)}},
					DcId:          meta.DCID,
				},
			}
		}
	} else if m.MediaType == "document" {
		var meta storedMediaMeta
		if err := json.Unmarshal(m.MediaJSON, &meta); err == nil && meta.FileID != 0 {
			var attrs []tl.DocumentAttributeClass
			if meta.FileName != "" {
				attrs = append(attrs, &tl.DocumentAttributeFilename{FileName: meta.FileName})
			}
			media = &tl.MessageMediaDocument{
				Document: &tl.Document{
					Id:            meta.FileID,
					AccessHash:    meta.AccessHash,
					FileReference: meta.FileRef,
					Date:          meta.Date,
					MimeType:      meta.MimeType,
					Size:          meta.Size,
					DcId:          meta.DCID,
					Attributes:    attrs,
				},
			}
		}
	} else if m.MediaType == "poll" {
		var meta storedMediaMeta
		if err := json.Unmarshal(m.MediaJSON, &meta); err == nil && meta.PollID != 0 {
			ans := make([]tl.PollAnswerClass, 0, len(meta.PollAnswers))
			for _, o := range meta.PollAnswers {
				ans = append(ans, &tl.PollAnswer{
					Text:   &tl.TextWithEntities{Text: o.Text},
					Option: o.Option,
				})
			}
			media = &tl.MessageMediaPoll{
				Poll: &tl.Poll{
					Id:             meta.PollID,
					MultipleChoice: meta.PollMulti,
					Quiz:           meta.PollQuiz,
					Question:       &tl.TextWithEntities{Text: meta.PollQuestion},
					Answers:        ans,
				},
				Results: &tl.PollResults{TotalVoters: tl.Ptr(int32(0))},
			}
		}
	}

	var editDate *int32
	if m.EditDate != nil {
		editDate = tl.Ptr(int32(m.EditDate.Unix()))
	}

	var replyTo tl.MessageReplyHeaderClass
	if m.ReplyToMsgID > 0 {
		replyTo = &tl.MessageReplyHeader{ReplyToMsgId: tl.Ptr(m.ReplyToMsgID)}
	}

	return &tl.Message{
		Out:      m.Out,
		Id:       m.MsgID,
		FromId:   fromID,
		PeerId:   peerToTL(m.PeerType, m.PeerID),
		ReplyTo:  replyTo,
		Date:     int32(m.Date.Unix()),
		Message:  m.Message,
		Media:    media,
		EditDate: editDate,
	}
}

func defaultNotifySettings() *tl.PeerNotifySettings {
	return &tl.PeerNotifySettings{
		ShowPreviews: tl.FromBool(true),
		Silent:       tl.FromBool(false),
		MuteUntil:    tl.Ptr(int32(0)),
	}
}
