package rpc

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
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

func (r *Router) chatToTL(c *store.ChatRow, count int32, viewerID int64) tl.ChatClass {
	if c == nil {
		return &tl.ChatEmpty{Id: 0}
	}
	return &tl.Chat{
		Creator:             viewerID != 0 && c.CreatorID == viewerID,
		Deactivated:         c.Deactivated,
		Id:                  c.ID,
		Title:               c.Title,
		Photo:               &tl.ChatPhotoEmpty{},
		ParticipantsCount:   count,
		Date:                int32(c.Date.Unix()),
		Version:             c.Version,
		DefaultBannedRights: &tl.ChatBannedRights{},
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

func encodeEntities(entities *[]tl.MessageEntityClass) []byte {
	if entities == nil || len(*entities) == 0 {
		return nil
	}
	encoded := make([]string, 0, len(*entities))
	for _, ent := range *entities {
		if ent == nil {
			continue
		}
		if raw, err := tl.Marshal(ent); err == nil && len(raw) > 0 {
			encoded = append(encoded, base64.StdEncoding.EncodeToString(raw))
		}
	}
	if len(encoded) == 0 {
		return nil
	}
	b, _ := json.Marshal(encoded)
	return b
}

func decodeStoredEntities(entitiesJSON []byte) *[]tl.MessageEntityClass {
	if len(entitiesJSON) == 0 || string(entitiesJSON) == "[]" {
		return nil
	}
	var encoded []string
	if err := json.Unmarshal(entitiesJSON, &encoded); err != nil || len(encoded) == 0 {
		return nil
	}
	out := make([]tl.MessageEntityClass, 0, len(encoded))
	for _, s := range encoded {
		raw, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			continue
		}
		obj, err := tl.Unmarshal(raw)
		if err != nil {
			continue
		}
		if ent, ok := obj.(tl.MessageEntityClass); ok {
			out = append(out, ent)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return &out
}

func decodeStoredMediaAndService(mediaType string, mediaJSON []byte) (tl.MessageActionClass, tl.MessageMediaClass) {
	if mediaType == "service" {
		var svc struct {
			ActionTL string `json:"action_tl"`
		}
		if err := json.Unmarshal(mediaJSON, &svc); err == nil && svc.ActionTL != "" {
			if raw, derr := base64.StdEncoding.DecodeString(svc.ActionTL); derr == nil {
				if obj, uerr := tl.Unmarshal(raw); uerr == nil {
					if act, ok := obj.(tl.MessageActionClass); ok {
						return act, nil
					}
				}
			}
		}
		return nil, nil
	}

	var meta storedMediaMeta
	if err := json.Unmarshal(mediaJSON, &meta); err != nil && mediaType != "dice" {
		return nil, nil
	}
	switch mediaType {
	case "photo":
		if meta.FileID == 0 {
			return nil, nil
		}
		w, h := meta.Width, meta.Height
		if w <= 0 {
			w = 800
		}
		if h <= 0 {
			h = 600
		}
		return nil, &tl.MessageMediaPhoto{
			Photo: &tl.Photo{
				Id:            meta.FileID,
				AccessHash:    meta.AccessHash,
				FileReference: meta.FileRef,
				Date:          meta.Date,
				Sizes:         []tl.PhotoSizeClass{&tl.PhotoSize{Type: "x", W: w, H: h, Size: int32(meta.Size)}},
				DcId:          meta.DCID,
			},
		}
	case "document":
		if meta.FileID == 0 {
			return nil, nil
		}
		var attrs []tl.DocumentAttributeClass
		for _, aStr := range meta.AttributesTL {
			if raw, derr := base64.StdEncoding.DecodeString(aStr); derr == nil {
				if obj, uerr := tl.Unmarshal(raw); uerr == nil {
					if attr, ok := obj.(tl.DocumentAttributeClass); ok {
						attrs = append(attrs, attr)
					}
				}
			}
		}
		if len(attrs) == 0 && meta.FileName != "" {
			attrs = append(attrs, &tl.DocumentAttributeFilename{FileName: meta.FileName})
		}
		var thumbs *[]tl.PhotoSizeClass
		if meta.HasThumb {
			tw, th := meta.ThumbWidth, meta.ThumbHeight
			if tw <= 0 {
				tw = 128
			}
			if th <= 0 {
				th = 128
			}
			tSlice := []tl.PhotoSizeClass{&tl.PhotoSize{Type: "m", W: tw, H: th, Size: meta.ThumbSize}}
			thumbs = &tSlice
		}
		return nil, &tl.MessageMediaDocument{
			Document: &tl.Document{
				Id:            meta.FileID,
				AccessHash:    meta.AccessHash,
				FileReference: meta.FileRef,
				Date:          meta.Date,
				MimeType:      meta.MimeType,
				Size:          meta.Size,
				Thumbs:        thumbs,
				DcId:          meta.DCID,
				Attributes:    attrs,
			},
		}
	case "poll":
		if meta.PollID == 0 {
			return nil, nil
		}
		ans := make([]tl.PollAnswerClass, 0, len(meta.PollAnswers))
		for _, o := range meta.PollAnswers {
			ans = append(ans, &tl.PollAnswer{
				Text:   &tl.TextWithEntities{Text: o.Text},
				Option: o.Option,
			})
		}
		return nil, &tl.MessageMediaPoll{
			Poll: &tl.Poll{
				Id:             meta.PollID,
				MultipleChoice: meta.PollMulti,
				Quiz:           meta.PollQuiz,
				Question:       &tl.TextWithEntities{Text: meta.PollQuestion},
				Answers:        ans,
			},
			Results: &tl.PollResults{TotalVoters: tl.Ptr(int32(0))},
		}
	case "invoice":
		if meta.InvoiceTitle == "" {
			return nil, nil
		}
		return nil, &tl.MessageMediaInvoice{
			Title:       meta.InvoiceTitle,
			Description: meta.InvoiceDesc,
			Currency:    meta.InvoiceCurrency,
			TotalAmount: meta.InvoiceAmount,
			StartParam:  meta.InvoiceStartParam,
		}
	case "dice":
		emo := meta.DiceEmoticon
		if emo == "" {
			emo = "🎲"
		}
		val := meta.DiceValue
		if val <= 0 {
			val = 6
		}
		return nil, &tl.MessageMediaDice{
			Value:    val,
			Emoticon: emo,
		}
	case "geo":
		return nil, &tl.MessageMediaGeo{
			Geo: &tl.GeoPoint{Lat: meta.GeoLat, Long: meta.GeoLong, AccessHash: 1},
		}
	case "venue":
		return nil, &tl.MessageMediaVenue{
			Geo:       &tl.GeoPoint{Lat: meta.GeoLat, Long: meta.GeoLong, AccessHash: 1},
			Title:     meta.VenueTitle,
			Address:   meta.VenueAddr,
			Provider:  meta.VenueProv,
			VenueId:   meta.VenueID,
			VenueType: meta.VenueType,
		}
	case "contact":
		return nil, &tl.MessageMediaContact{
			PhoneNumber: meta.ContactPhone,
			FirstName:   meta.ContactFirst,
			LastName:    meta.ContactLast,
			Vcard:       meta.ContactVcard,
			UserId:      meta.ContactUID,
		}
	}
	return nil, nil
}

func buildTLMessage(
	id int32,
	out, pinned, post bool,
	fromID, peerID tl.PeerClass,
	replyToMsgID int32,
	date time.Time,
	editDate *time.Time,
	text, mediaType string,
	mediaJSON, entitiesJSON []byte,
	views, forwards *int32,
) tl.MessageClass {
	if act, media := decodeStoredMediaAndService(mediaType, mediaJSON); act != nil {
		var replyTo tl.MessageReplyHeaderClass
		if replyToMsgID > 0 {
			replyTo = &tl.MessageReplyHeader{ReplyToMsgId: tl.Ptr(replyToMsgID)}
		}
		return &tl.MessageService{
			Out:     out,
			Post:    post,
			Id:      id,
			FromId:  fromID,
			PeerId:  peerID,
			ReplyTo: replyTo,
			Date:    int32(date.Unix()),
			Action:  act,
		}
	} else {
		var editDatePtr *int32
		if editDate != nil {
			editDatePtr = tl.Ptr(int32(editDate.Unix()))
		}
		var replyTo tl.MessageReplyHeaderClass
		if replyToMsgID > 0 {
			replyTo = &tl.MessageReplyHeader{ReplyToMsgId: tl.Ptr(replyToMsgID)}
		}
		return &tl.Message{
			Out:      out,
			Post:     post,
			Pinned:   pinned,
			Id:       id,
			FromId:   fromID,
			PeerId:   peerID,
			ReplyTo:  replyTo,
			Date:     int32(date.Unix()),
			Message:  text,
			Media:    media,
			Entities: normalizeAndParseEntities(text, decodeStoredEntities(entitiesJSON), 0),
			EditDate: editDatePtr,
			Views:    views,
			Forwards: forwards,
		}
	}
}

func (r *Router) channelMessageToTL(m store.ChannelMessageRow, ch *store.ChannelRow, viewerID int64) tl.MessageClass {
	var fromID tl.PeerClass
	if m.FromID != 0 {
		fromID = &tl.PeerUser{UserId: m.FromID}
	} else {
		fromID = &tl.PeerChannel{ChannelId: m.ChannelID}
	}
	isPost := ch != nil && ch.Broadcast
	out := viewerID != 0 && m.FromID == viewerID && !isPost
	var chFrom tl.PeerClass = fromID
	if isPost {
		chFrom = nil
	}
	return buildTLMessage(
		m.MsgID, out, m.Pinned, isPost,
		chFrom, &tl.PeerChannel{ChannelId: m.ChannelID},
		m.ReplyToMsgID, m.Date, m.EditDate,
		m.Message, m.MediaType, m.MediaJSON, m.EntitiesJSON,
		tl.Ptr(m.Views), tl.Ptr(m.Forwards),
	)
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
	PollID            int64              `json:"poll_id,omitempty"`
	PollQuestion      string             `json:"poll_question,omitempty"`
	PollAnswers       []storedPollOption `json:"poll_answers,omitempty"`
	PollMulti         bool               `json:"poll_multi,omitempty"`
	PollQuiz          bool               `json:"poll_quiz,omitempty"`
	InvoiceTitle      string             `json:"invoice_title,omitempty"`
	InvoiceDesc       string             `json:"invoice_desc,omitempty"`
	InvoiceCurrency   string             `json:"invoice_currency,omitempty"`
	InvoiceAmount     int64              `json:"invoice_amount,omitempty"`
	InvoiceStartParam string             `json:"invoice_start_param,omitempty"`
	InvoiceMonths     int32              `json:"invoice_months,omitempty"`
	AttributesTL      []string           `json:"attributes_tl,omitempty"`
	HasThumb          bool               `json:"has_thumb,omitempty"`
	ThumbWidth        int32              `json:"thumb_w,omitempty"`
	ThumbHeight       int32              `json:"thumb_h,omitempty"`
	ThumbSize         int32              `json:"thumb_size,omitempty"`
	DiceEmoticon      string             `json:"dice_emoticon,omitempty"`
	DiceValue         int32              `json:"dice_value,omitempty"`
	GeoLat            float64            `json:"geo_lat,omitempty"`
	GeoLong           float64            `json:"geo_long,omitempty"`
	VenueTitle        string             `json:"venue_title,omitempty"`
	VenueAddr         string             `json:"venue_addr,omitempty"`
	VenueProv         string             `json:"venue_prov,omitempty"`
	VenueID           string             `json:"venue_id,omitempty"`
	VenueType         string             `json:"venue_type,omitempty"`
	ContactPhone      string             `json:"contact_phone,omitempty"`
	ContactFirst      string             `json:"contact_first,omitempty"`
	ContactLast       string             `json:"contact_last,omitempty"`
	ContactVcard      string             `json:"contact_vcard,omitempty"`
	ContactUID        int64              `json:"contact_uid,omitempty"`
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
	return buildTLMessage(
		m.MsgID, m.Out, false, false,
		fromID, peerToTL(m.PeerType, m.PeerID),
		m.ReplyToMsgID, m.Date, m.EditDate,
		m.Message, m.MediaType, m.MediaJSON, m.EntitiesJSON,
		nil, nil,
	)
}

func defaultNotifySettings() *tl.PeerNotifySettings {
	return &tl.PeerNotifySettings{
		ShowPreviews: tl.FromBool(true),
		Silent:       tl.FromBool(false),
		MuteUntil:    tl.Ptr(int32(0)),
	}
}

func notifySettingsToTL(row *store.NotifySettingsRow) *tl.PeerNotifySettings {
	if row == nil {
		return defaultNotifySettings()
	}
	return &tl.PeerNotifySettings{
		ShowPreviews: tl.FromBool(row.ShowPreviews),
		Silent:       tl.FromBool(row.Silent),
		MuteUntil:    tl.Ptr(row.MuteUntil),
		StoriesMuted: tl.FromBool(row.StoriesMuted),
	}
}

func (r *Router) checkUserBlocked(ctx context.Context, senderID, targetID int64) error {
	if senderID == 0 || targetID == 0 || senderID == targetID {
		return nil
	}
	if b, _ := r.store.IsBlocked(ctx, targetID, senderID); b {
		return &session.RPCError{Code: 403, Message: "USER_IS_BLOCKED"}
	}
	if b, _ := r.store.IsBlocked(ctx, senderID, targetID); b {
		return &session.RPCError{Code: 403, Message: "USER_IS_BLOCKED"}
	}
	return nil
}

func (r *Router) userPeerSettingsToTL(ctx context.Context, viewerID, targetID int64) *tl.PeerSettings {
	if viewerID == 0 || targetID == 0 || viewerID == targetID {
		return &tl.PeerSettings{}
	}
	isContact, _ := r.store.IsContact(ctx, viewerID, targetID)
	blocked, _ := r.store.IsBlocked(ctx, viewerID, targetID)
	return &tl.PeerSettings{
		ReportSpam:   !isContact && !blocked,
		AddContact:   !isContact && !blocked,
		BlockContact: !isContact && !blocked,
	}
}

func (r *Router) hydrateUserFull(ctx context.Context, viewerID, targetID int64, full *tl.UserFull) {
	if full == nil {
		return
	}
	if blocked, err := r.store.IsBlocked(ctx, viewerID, targetID); err == nil && blocked {
		full.Blocked = true
	}
	if hidden, err := r.store.IsStoryPeerHidden(ctx, viewerID, targetID); err == nil && hidden {
		full.BlockedMyStoriesFrom = true
	}
	if note, _, err := r.store.GetContactNote(ctx, viewerID, targetID); err == nil && note != "" {
		full.Note = &tl.TextWithEntities{Text: note}
	}
	full.Settings = r.userPeerSettingsToTL(ctx, viewerID, targetID)

	if ns, err := r.store.GetNotifySettings(ctx, viewerID, fmt.Sprintf("user:%d", targetID)); err == nil && ns != nil {
		full.NotifySettings = notifySettingsToTL(ns)
	} else if defNS, err := r.store.GetNotifySettings(ctx, viewerID, "users"); err == nil && defNS != nil {
		full.NotifySettings = notifySettingsToTL(defNS)
	}

	var bday tl.Birthday
	var wrappedBday struct {
		Birthday tl.Birthday `json:"Birthday"`
	}
	if ok, _ := r.store.GetKV(ctx, targetID, "account", "birthday", &bday); ok && bday.Day > 0 && bday.Month > 0 {
		full.Birthday = &bday
	} else if ok, _ := r.store.GetKV(ctx, targetID, "account", "birthday", &wrappedBday); ok && wrappedBday.Birthday.Day > 0 && wrappedBday.Birthday.Month > 0 {
		cp := wrappedBday.Birthday
		full.Birthday = &cp
	}

	var pchan int64
	if ok, _ := r.store.GetKV(ctx, targetID, "account", "personal_channel", &pchan); ok && pchan > 0 {
		full.PersonalChannelId = &pchan
	}

	if kvs, err := r.store.ListKV(ctx, targetID, "saved_music"); err == nil && len(kvs) > 0 {
		var ids []int64
		for k := range kvs {
			if id, err := strconv.ParseInt(k, 10, 64); err == nil && id > 0 {
				ids = append(ids, id)
			}
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] > ids[j] })
		for _, id := range ids {
			if f, err := r.store.GetFileByID(ctx, id); err == nil && f != nil {
				full.SavedMusic = fileRowToDocument(f)
				break
			}
		}
	}
}

func (r *Router) usersGetRequirementsToContactImpl(ctx context.Context, sc *session.SessionContext, uid int64, in *tl.UsersGetRequirementsToContactRequest) (tl.Object, error) {
	out := make([]tl.RequirementToContactClass, len(in.Id))
	for i, iu := range in.Id {
		out[i] = &tl.RequirementToContactEmpty{}
		tid, err := resolveInputUserID(sc, iu)
		if err != nil || tid == 0 || tid == uid {
			continue
		}
		var gp struct {
			NewNoncontactPeersRequirePremium bool   `json:"NewNoncontactPeersRequirePremium"`
			NoncontactPeersPaidStars         *int64 `json:"NoncontactPeersPaidStars"`
		}
		if ok, _ := r.store.GetKV(ctx, tid, "account", "global_privacy", &gp); ok {
			isContact, _ := r.store.IsContact(ctx, tid, uid)
			if !isContact {
				if gp.NoncontactPeersPaidStars != nil && *gp.NoncontactPeersPaidStars > 0 {
					out[i] = &tl.RequirementToContactPaidMessages{StarsAmount: *gp.NoncontactPeersPaidStars}
				} else if gp.NewNoncontactPeersRequirePremium {
					out[i] = &tl.RequirementToContactPremium{}
				}
			}
		}
	}
	return &tl.VectorObject[tl.RequirementToContactClass]{Items: out}, nil
}

func (r *Router) usersGetSavedMusicImpl(ctx context.Context, sc *session.SessionContext, uid int64, in *tl.UsersGetSavedMusicRequest) (tl.Object, error) {
	targetID, err := resolveInputUserID(sc, in.Id)
	if err != nil || targetID == 0 {
		targetID = uid
	}
	kvs, _ := r.store.ListKV(ctx, targetID, "saved_music")
	ids := make([]int64, 0, len(kvs))
	for k := range kvs {
		if id, err := strconv.ParseInt(k, 10, 64); err == nil && id > 0 {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] > ids[j] })
	total := int32(len(ids))
	offset := int(in.Offset)
	if offset < 0 {
		offset = 0
	}
	if offset > len(ids) {
		offset = len(ids)
	}
	limit := int(in.Limit)
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	end := offset + limit
	if end > len(ids) {
		end = len(ids)
	}
	docs := make([]tl.DocumentClass, 0, end-offset)
	for _, id := range ids[offset:end] {
		if f, err := r.store.GetFileByID(ctx, id); err == nil && f != nil {
			docs = append(docs, fileRowToDocument(f))
		}
	}
	return &tl.UsersSavedMusic{
		Count:     total,
		Documents: docs,
	}, nil
}

func (r *Router) usersSuggestBirthdayImpl(ctx context.Context, sc *session.SessionContext, uid int64, in *tl.UsersSuggestBirthdayRequest) (tl.Object, error) {
	targetID, err := resolveInputUserID(sc, in.Id)
	if err != nil || targetID == 0 {
		return nil, &session.RPCError{Code: 400, Message: "USER_ID_INVALID"}
	}
	if err := r.checkUserBlocked(ctx, uid, targetID); err != nil {
		return nil, err
	}
	act := &tl.MessageActionSuggestBirthday{Birthday: in.Birthday}
	upds, users := r.deliverServiceAction(ctx, sc, uid, targetID, time.Now().UnixNano(), act)
	return &tl.Updates{
		Updates: upds,
		Users:   users,
		Date:    int32(time.Now().Unix()),
	}, nil
}
