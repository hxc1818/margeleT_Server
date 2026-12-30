package rpc

import (
	"context"
	"strings"
	"unicode/utf16"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

type docKindFlags struct {
	isSticker     bool
	isCustomEmoji bool
	isAnimated    bool
	isVideo       bool
	isRoundVideo  bool
	isVoice       bool
	isMusic       bool
}

func classifyDocumentAttributes(attrs []tl.DocumentAttributeClass) docKindFlags {
	var f docKindFlags
	for _, attr := range attrs {
		switch a := attr.(type) {
		case *tl.DocumentAttributeSticker:
			f.isSticker = true
		case *tl.DocumentAttributeCustomEmoji:
			f.isCustomEmoji = true
		case *tl.DocumentAttributeAnimated:
			f.isAnimated = true
		case *tl.DocumentAttributeVideo:
			if a.RoundMessage {
				f.isRoundVideo = true
			} else {
				f.isVideo = true
			}
		case *tl.DocumentAttributeAudio:
			if a.Voice {
				f.isVoice = true
			} else {
				f.isMusic = true
			}
		}
	}
	return f
}

func sliceUTF16EntityText(text string, offset, length int32) string {
	if offset < 0 || length <= 0 || text == "" {
		return ""
	}
	units := utf16.Encode([]rune(text))
	start := int(offset)
	end := start + int(length)
	if start >= len(units) {
		return ""
	}
	if end > len(units) {
		end = len(units)
	}
	return string(utf16.Decode(units[start:end]))
}

func messageEntitiesForFilter(m store.MessageRow) []tl.MessageEntityClass {
	if stored := decodeStoredEntities(m.EntitiesJSON); stored != nil && len(*stored) > 0 {
		return *stored
	}
	if parsed := normalizeAndParseEntities(m.Message, nil, 0); parsed != nil && len(*parsed) > 0 {
		return *parsed
	}
	return nil
}

func messageMatchesFilter(m store.MessageRow, f tl.MessagesFilterClass, pinnedSet map[int32]bool, selfUID int64, selfUsername string) bool {
	if f == nil {
		return true
	}
	act, media := decodeStoredMediaAndService(m.MediaType, m.MediaJSON)
	var df docKindFlags
	if m.MediaType == "document" {
		if docMedia, ok := media.(*tl.MessageMediaDocument); ok {
			if doc, ok := docMedia.Document.(*tl.Document); ok {
				df = classifyDocumentAttributes(doc.Attributes)
			}
		}
	}

	switch flt := f.(type) {
	case *tl.InputMessagesFilterEmpty:
		return true
	case *tl.InputMessagesFilterPhotos:
		return m.MediaType == "photo"
	case *tl.InputMessagesFilterVideo:
		return m.MediaType == "video" || (m.MediaType == "document" && df.isVideo && !df.isAnimated && !df.isSticker && !df.isCustomEmoji)
	case *tl.InputMessagesFilterRoundVideo:
		return m.MediaType == "round" || (m.MediaType == "document" && df.isRoundVideo)
	case *tl.InputMessagesFilterPhotoVideo:
		return m.MediaType == "photo" || m.MediaType == "video" || (m.MediaType == "document" && df.isVideo && !df.isAnimated && !df.isSticker && !df.isCustomEmoji)
	case *tl.InputMessagesFilterVoice:
		return m.MediaType == "voice" || (m.MediaType == "document" && df.isVoice)
	case *tl.InputMessagesFilterRoundVoice:
		return m.MediaType == "voice" || m.MediaType == "round" || (m.MediaType == "document" && (df.isVoice || df.isRoundVideo))
	case *tl.InputMessagesFilterMusic:
		return m.MediaType == "audio" || (m.MediaType == "document" && df.isMusic)
	case *tl.InputMessagesFilterGif:
		return m.MediaType == "gif" || m.MediaType == "animation" || (m.MediaType == "document" && df.isAnimated && !df.isSticker && !df.isCustomEmoji)
	case *tl.InputMessagesFilterDocument:
		return m.MediaType == "document" && !df.isSticker && !df.isCustomEmoji && !df.isAnimated && !df.isVideo && !df.isRoundVideo && !df.isVoice && !df.isMusic
	case *tl.InputMessagesFilterUrl:
		for _, ent := range messageEntitiesForFilter(m) {
			switch ent.(type) {
			case *tl.MessageEntityUrl, *tl.MessageEntityTextUrl:
				return true
			}
		}
		return false
	case *tl.InputMessagesFilterPoll:
		return m.MediaType == "poll"
	case *tl.InputMessagesFilterGeo:
		return m.MediaType == "geo" || m.MediaType == "venue"
	case *tl.InputMessagesFilterContacts:
		return m.MediaType == "contact"
	case *tl.InputMessagesFilterPinned:
		return pinnedSet[m.MsgID]
	case *tl.InputMessagesFilterChatPhotos:
		switch act.(type) {
		case *tl.MessageActionChatEditPhoto, *tl.MessageActionChatDeletePhoto:
			return true
		default:
			return false
		}
	case *tl.InputMessagesFilterPhoneCalls:
		pc, ok := act.(*tl.MessageActionPhoneCall)
		if !ok {
			return false
		}
		if flt.Missed {
			_, isMissed := pc.Reason.(*tl.PhoneCallDiscardReasonMissed)
			return isMissed || pc.Duration == nil
		}
		return true
	case *tl.InputMessagesFilterMyMentions:
		for _, ent := range messageEntitiesForFilter(m) {
			switch e := ent.(type) {
			case *tl.MessageEntityMentionName:
				if selfUID != 0 && e.UserId == selfUID {
					return true
				}
			case *tl.MessageEntityMention:
				if selfUsername != "" {
					mentioned := strings.TrimPrefix(sliceUTF16EntityText(m.Message, e.Offset, e.Length), "@")
					if strings.EqualFold(mentioned, selfUsername) {
						return true
					}
				}
			}
		}
		return false
	default:
		return false
	}
}

type messageSearchOpts struct {
	Q            string
	Filter       tl.MessagesFilterClass
	FromID       int64
	MinDate      int32
	MaxDate      int32
	MinID        int32
	MaxID        int32
	PinnedSet    map[int32]bool
	SelfUID      int64
	SelfUsername string
}

func filterMessagesForSearch(rows []store.MessageRow, opts messageSearchOpts) []store.MessageRow {
	qLower := strings.ToLower(strings.TrimSpace(opts.Q))
	matched := make([]store.MessageRow, 0, len(rows))
	for _, m := range rows {
		if m.Deleted {
			continue
		}
		if opts.FromID != 0 && m.FromID != opts.FromID {
			continue
		}
		ts := int32(m.Date.Unix())
		if opts.MinDate > 0 && ts < opts.MinDate {
			continue
		}
		if opts.MaxDate > 0 && ts > opts.MaxDate {
			continue
		}
		if opts.MinID > 0 && m.MsgID <= opts.MinID {
			continue
		}
		if opts.MaxID > 0 && m.MsgID >= opts.MaxID {
			continue
		}
		if qLower != "" && !strings.Contains(strings.ToLower(m.Message), qLower) {
			continue
		}
		if !messageMatchesFilter(m, opts.Filter, opts.PinnedSet, opts.SelfUID, opts.SelfUsername) {
			continue
		}
		matched = append(matched, m)
	}
	return matched
}

func paginateSearchMatches(matched []store.MessageRow, offsetID, addOffset, limit int32) (int32, []store.MessageRow) {
	total := int32(len(matched))
	if len(matched) == 0 {
		return 0, nil
	}
	start := 0
	if offsetID > 0 {
		for start < len(matched) && matched[start].MsgID >= offsetID {
			start++
		}
	}
	if addOffset != 0 {
		start += int(addOffset)
	}
	if start < 0 {
		start = 0
	}
	if start >= len(matched) {
		return total, nil
	}
	effLimit := int(limit)
	if effLimit <= 0 || effLimit > 100 {
		effLimit = 20
	}
	end := start + effLimit
	if end > len(matched) {
		end = len(matched)
	}
	return total, matched[start:end]
}

func (r *Router) selfUsernameForSearch(ctx context.Context, uid int64) string {
	if u, err := r.store.GetUserByID(ctx, uid); err == nil && u != nil && u.Username != nil {
		return *u.Username
	}
	return ""
}

func (r *Router) messagesSearch(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSearchRequest)
	pt, pid, perr := resolveInputPeer(sc, in.Peer)
	if perr != nil || pid == 0 {
		return &tl.MessagesMessagesSlice{}, nil
	}
	var fromID int64
	if in.FromId != nil {
		if _, fid, ferr := resolveInputPeer(sc, in.FromId); ferr == nil && fid != 0 {
			fromID = fid
		}
	}
	rows, err := r.store.ListPeerMessagesForSearch(ctx, uid, pt, pid, 2000)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	pinnedSet, _ := r.store.ListAllPinnedMsgIDs(ctx, pt, pid)
	opts := messageSearchOpts{
		Q:            in.Q,
		Filter:       in.Filter,
		FromID:       fromID,
		MinDate:      in.MinDate,
		MaxDate:      in.MaxDate,
		MinID:        in.MinId,
		MaxID:        in.MaxId,
		PinnedSet:    pinnedSet,
		SelfUID:      uid,
		SelfUsername: r.selfUsernameForSearch(ctx, uid),
	}
	matched := filterMessagesForSearch(rows, opts)
	total, page := paginateSearchMatches(matched, in.OffsetId, in.AddOffset, in.Limit)

	tlMsgs := make([]tl.MessageClass, 0, len(page))
	for _, m := range page {
		tlMsgs = append(tlMsgs, r.messageRowToTL(m))
	}
	r.hydrateMessageReactions(ctx, uid, tlMsgs)
	users, chats := r.collectPeersForMessages(ctx, uid, page, nil, nil)
	return &tl.MessagesMessagesSlice{
		Count:    total,
		Messages: tlMsgs,
		Chats:    chats,
		Users:    users,
	}, nil
}

func (r *Router) messagesSearchGlobal(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSearchGlobalRequest)
	var pt int16
	var pid int64
	if in.Community != nil {
		if chID, cerr := resolveInputChannelID(in.Community); cerr == nil && chID != 0 {
			pt, pid = store.PeerTypeChannel, chID
		}
	}
	rows, err := r.store.ListPeerMessagesForSearch(ctx, uid, pt, pid, 2000)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	if in.BroadcastsOnly || in.GroupsOnly || in.UsersOnly {
		filtered := make([]store.MessageRow, 0, len(rows))
		for _, m := range rows {
			switch {
			case in.BroadcastsOnly && m.PeerType == store.PeerTypeChannel:
				filtered = append(filtered, m)
			case in.GroupsOnly && m.PeerType == store.PeerTypeChat:
				filtered = append(filtered, m)
			case in.UsersOnly && m.PeerType == store.PeerTypeUser:
				filtered = append(filtered, m)
			}
		}
		rows = filtered
	}
	var pinnedSet map[int32]bool
	if pid != 0 {
		pinnedSet, _ = r.store.ListAllPinnedMsgIDs(ctx, pt, pid)
	}
	opts := messageSearchOpts{
		Q:            in.Q,
		Filter:       in.Filter,
		MinDate:      in.MinDate,
		MaxDate:      in.MaxDate,
		PinnedSet:    pinnedSet,
		SelfUID:      uid,
		SelfUsername: r.selfUsernameForSearch(ctx, uid),
	}
	matched := filterMessagesForSearch(rows, opts)
	total, page := paginateSearchMatches(matched, in.OffsetId, 0, in.Limit)

	tlMsgs := make([]tl.MessageClass, 0, len(page))
	for _, m := range page {
		tlMsgs = append(tlMsgs, r.messageRowToTL(m))
	}
	r.hydrateMessageReactions(ctx, uid, tlMsgs)
	users, chats := r.collectPeersForMessages(ctx, uid, page, nil, nil)
	return &tl.MessagesMessagesSlice{
		Count:    total,
		Messages: tlMsgs,
		Chats:    chats,
		Users:    users,
	}, nil
}

func (r *Router) messagesGetSearchCounters(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetSearchCountersRequest)
	pt, pid, perr := resolveInputPeer(sc, in.Peer)

	var rows []store.MessageRow
	var pinnedSet map[int32]bool
	var selfUsername string
	if perr == nil && pid != 0 {
		rows, _ = r.store.ListPeerMessagesForSearch(ctx, uid, pt, pid, 2000)
		pinnedSet, _ = r.store.ListAllPinnedMsgIDs(ctx, pt, pid)
		selfUsername = r.selfUsernameForSearch(ctx, uid)
	}

	out := make([]tl.MessagesSearchCounterClass, 0, len(in.Filters))
	for _, f := range in.Filters {
		var cnt int32
		if perr == nil && pid != 0 {
			for _, m := range rows {
				if messageMatchesFilter(m, f, pinnedSet, uid, selfUsername) {
					cnt++
				}
			}
		}
		out = append(out, &tl.MessagesSearchCounter{Filter: f, Count: cnt})
	}
	return &tl.VectorObject[tl.MessagesSearchCounterClass]{Items: out}, nil
}

func (r *Router) buildSearchResultsPositions(ctx context.Context, uid int64, sc *session.SessionContext, in *tl.MessagesGetSearchResultsPositionsRequest) (*tl.MessagesSearchResultsPositions, error) {
	pt, pid, perr := resolveInputPeer(sc, in.Peer)
	if perr != nil || pid == 0 {
		return &tl.MessagesSearchResultsPositions{}, nil
	}
	rows, err := r.store.ListPeerMessagesForSearch(ctx, uid, pt, pid, 2000)
	if err != nil {
		return &tl.MessagesSearchResultsPositions{}, nil
	}
	pinnedSet, _ := r.store.ListAllPinnedMsgIDs(ctx, pt, pid)
	opts := messageSearchOpts{
		Filter:       in.Filter,
		PinnedSet:    pinnedSet,
		SelfUID:      uid,
		SelfUsername: r.selfUsernameForSearch(ctx, uid),
	}
	matched := filterMessagesForSearch(rows, opts)
	total := int32(len(matched))
	if total == 0 {
		return &tl.MessagesSearchResultsPositions{}, nil
	}
	lim := int(in.Limit)
	if lim <= 0 || lim > 100 {
		lim = 20
	}
	positions := make([]tl.SearchResultsPositionClass, 0, lim)
	for idx, m := range matched {
		if in.OffsetId > 0 && m.MsgID >= in.OffsetId {
			continue
		}
		positions = append(positions, &tl.SearchResultPosition{
			MsgId:  m.MsgID,
			Date:   int32(m.Date.Unix()),
			Offset: int32(idx),
		})
		if len(positions) >= lim {
			break
		}
	}
	return &tl.MessagesSearchResultsPositions{
		Count:     total,
		Positions: positions,
	}, nil
}
